package service

import (
	"net/http"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/google/uuid"
)

// codexUpstreamMinVersion 上游 /backend-api/codex 接受的最低 version 头：
// 若请求携带 version 且低于该值，上游直接 404（issue #3901，2026-07 实测）。
const codexUpstreamMinVersion = "0.144.0"

// codexClientVersionMaxLen 官方版本号均为短 ASCII 串，远低于此上限。
const codexClientVersionMaxLen = 64

// codexClientVersionPattern 允许 0.146.0 与 0.147.0-alpha.4 两类官方形态。
var codexClientVersionPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+){1,3}(-[0-9A-Za-z.]+)?$`)

// NormalizeCodexClientVersion 校验并归一化 Codex 客户端版本号，非法值返回空串。
// 该值会被拼进出站 User-Agent 与 version 头，必须拒绝任意字节，避免管理员误填或
// 自动同步拿到异常值时把不可控内容透给上游。
func NormalizeCodexClientVersion(version string) string {
	version = strings.TrimSpace(version)
	if version == "" || len(version) > codexClientVersionMaxLen || !codexClientVersionPattern.MatchString(version) {
		return ""
	}
	return version
}

// buildCodexCLIUserAgent 按版本号拼出规范 Codex CLI User-Agent。
// UA 形态只在 codexCLIUserAgentSuffix 一处定义，避免多处拼装漂移。
func buildCodexCLIUserAgent(version string) string {
	if version = NormalizeCodexClientVersion(version); version == "" {
		return codexCLIUserAgent
	}
	return openai.CodexDefaultOriginator + "/" + version + codexCLIUserAgentSuffix
}

// codexIdentityEnforcement 控制 enforceCodexIdentityHeaders 是否强制统一出站身份，
// 由 gateway.disable_codex_identity_enforcement 在服务构造时取反发布。
// 默认开启：上游会按客户端身份进行风控分层，命中风险身份的请求会拿到
// HTTP 200 + 流内 server_is_overloaded，本次请求即失败；强制统一出口可确保没有
// 请求带着第三方或陈旧身份出站。关闭后退回「仅按最终 UA 配对 originator」的收口语义。
var codexIdentityEnforcement = func() *atomic.Bool {
	v := &atomic.Bool{}
	v.Store(true)
	return v
}()

// SetCodexIdentityEnforcementEnabled 发布 Codex 出站身份强制统一开关。
// enforceCodexIdentityHeaders 是所有出站路径共用的纯函数收口点，无法在热路径注入配置，
// 故由持有配置的服务在构造时发布进程级快照。
func SetCodexIdentityEnforcementEnabled(enabled bool) {
	codexIdentityEnforcement.Store(enabled)
}

// openAIIdentityProfileFunc 返回当前生效的全局默认身份模板
// （OpenAIIdentityProfileService 发布；nil 表示未注入，解析退回编译期兜底）。
// 与版本解析器同一注入模式：热路径纯函数收口点拿不到服务实例。
type openAIIdentityProfileFunc func() *model.OpenAIIdentityProfile

var (
	openAIIdentityProfileMu       sync.RWMutex
	openAIIdentityProfileResolver openAIIdentityProfileFunc
)

// SetOpenAIIdentityProfileResolver 注入全局默认身份模板解析器。
func SetOpenAIIdentityProfileResolver(resolver openAIIdentityProfileFunc) {
	openAIIdentityProfileMu.Lock()
	defer openAIIdentityProfileMu.Unlock()
	openAIIdentityProfileResolver = resolver
}

// openAIIdentityProfileBuiltinFallback 返回编译期兜底模板：
// 等价于旧「无配置」时代的 Codex CLI 规范身份。
func openAIIdentityProfileBuiltinFallback() *model.OpenAIIdentityProfile {
	version := codexCLIVersion
	return &model.OpenAIIdentityProfile{
		Name:            OpenAIIdentityProfileBuiltinDefaultName,
		Scope:           model.OpenAIIdentityProfileScopeGlobal,
		IsBuiltin:       true,
		IdentityMode:    model.OpenAIIdentityProfileModeCodex,
		Originator:      openai.CodexCLIOriginator,
		ClientVersion:   version,
		UASuffix:        codexCLIUserAgentSuffix,
		VersionSource:   model.OpenAIIdentityProfileVersionBuiltin,
		FingerprintMode: model.OpenAIIdentityProfileFingerprintOff,
	}
}

// resolveOpenAIIdentityProfile 从进程级解析器取全局默认模板；
// 未注入或取到非法形态时退回编译期兜底。
func resolveOpenAIIdentityProfile() *model.OpenAIIdentityProfile {
	openAIIdentityProfileMu.RLock()
	resolver := openAIIdentityProfileResolver
	openAIIdentityProfileMu.RUnlock()
	if resolver != nil {
		if p := resolver(); p != nil {
			return p
		}
	}
	return openAIIdentityProfileBuiltinFallback()
}

// CodexCanonicalUserAgent 返回当前生效的规范 Codex User-Agent。
// 取值走与推理相同的解析链：全局默认身份模板 + 版本来源 + 编译期兜底。
// 供无账号句柄的出站路径（OAuth 换 Token / 刷新、models 探测、用量刷新）使用。
func CodexCanonicalUserAgent() string {
	return resolveCodexOutboundIdentity(nil).userAgent
}

// CodexCanonicalAuthIdentity 返回凭据面（auth.openai.com：换 Token / 刷新 / whoami）
// 出站请求的身份对：规范 User-Agent 与配套 originator，与推理解析链同源。
// 凭据面不发 version 头——真实 Codex 客户端在该面只携带 originator 与 User-Agent
// （codex-rs login/default_client.rs 的 default_headers()），version 门槛
// （issue #3901）只存在于 /backend-api/codex 推理面。
func CodexCanonicalAuthIdentity() (userAgent, originator string) {
	identity := resolveCodexOutboundIdentity(nil)
	return identity.userAgent, identity.originator
}

// ApplyCodexCanonicalAuthIdentity 为凭据面出站请求写入身份对（不含 version）。
func ApplyCodexCanonicalAuthIdentity(h http.Header) {
	if h == nil {
		return
	}
	userAgent, originator := CodexCanonicalAuthIdentity()
	h.Set("user-agent", userAgent)
	h.Set("originator", originator)
}

// CodexCanonicalClientVersion 返回当前生效的 Codex 客户端版本号。
func CodexCanonicalClientVersion() string {
	return resolveCodexOutboundIdentity(nil).version
}

// codexOutboundIdentity 出站身份三元组，三者必须同源自洽：
// originator 与 User-Agent 首段配套（否则上游 404，issue #3901），
// version 等于 User-Agent 的版本段且不低于上游门槛。
type codexOutboundIdentity struct {
	userAgent  string
	originator string
	version    string
}

// resolveCodexOutboundIdentity 由身份模板推导自洽的出站身份。
// 解析链唯一：传入模板（账号绑定或全局默认）→ 模板缺失字段回退编译期兜底。
// 旧的全局 setting UA / 版本链只经 EnsureBuiltinDefault 导入进内置模板，
// 不再参与运行期身份计算。
func resolveCodexOutboundIdentity(p *model.OpenAIIdentityProfile) codexOutboundIdentity {
	return resolveCodexOutboundIdentityWithCandidate(p, "")
}

// resolveCodexOutboundIdentityWithCandidate 在模板解析之上叠加账号级候选 UA。
// candidateUA 是管理员在账号 credentials.user_agent 的显式配置：只贡献客户端名
// 与 OS / 架构 / 终端指纹，版本段由模板版本来源重建，codex-tui 归一为 CLI，
// 不允许自相矛盾或陈旧身份。为空时纯模板驱动。
func resolveCodexOutboundIdentityWithCandidate(p *model.OpenAIIdentityProfile, candidateUA string) codexOutboundIdentity {
	if p == nil {
		p = resolveOpenAIIdentityProfile()
	}
	fallback := openAIIdentityProfileBuiltinFallback()

	originator := strings.TrimSpace(p.Originator)
	if originator == "" {
		originator = fallback.Originator
	}
	suffix := p.UASuffix
	if strings.TrimSpace(suffix) == "" {
		suffix = fallback.UASuffix
	}
	version := identityProfileVersion(p, fallback)

	if p.IdentityMode == model.OpenAIIdentityProfileModeCustom {
		// custom 模式：originator 与 UA 完全由模板声明，不要求官方 Codex 形态。
		// ClientVersion 存版本号（manual 来源时 Validate 必填），拼成
		// {originator}/{version} 前缀再挂 suffix 与 trailer。若含非法控制字节则回退规范身份。
		ua := originator + "/" + version + suffix
		if trailer := strings.TrimSpace(p.UATrailer); trailer != "" {
			ua += " " + trailer
		}
		if hasInvalidHTTPHeaderCtl(originator) || hasInvalidHTTPHeaderCtl(ua) {
			return codexOutboundIdentity{
				userAgent:  buildCodexCLIUserAgent(version),
				originator: openai.CodexCLIOriginator,
				version:    version,
			}
		}
		return codexOutboundIdentity{userAgent: ua, originator: originator, version: version}
	}

	// codex 模式：模板声明的 UA 形态优先。配对失败（非法字节 / 非官方
	// originator / CRLF 注入）时整体回退内置规范身份，绝不让不可控内容
	// 到达上游。旧 setting 或账号级 UA 可能仍保存 codex-tui，与 UA 首段
	// 一起归一为 CLI（不能只替换 originator）。
	// 候选优先级：账号未绑定模板时的显式 user_agent > 模板声明（含可选 UATrailer）。
	// 完整 UA 直接交给 PairCodexClientIdentity 校验原始字节——TrimSpace 会吞掉
	// 首尾换行，让 CRLF 注入绕过校验前不裁剪的不变式。
	ua := originator + "/" + version + suffix
	if p.UATrailer != "" {
		if hasInvalidHTTPHeaderCtl(p.UATrailer) {
			ua += " " + p.UATrailer
		} else if trailer := strings.TrimSpace(p.UATrailer); trailer != "" {
			ua += " " + trailer
		}
	}
	if strings.TrimSpace(candidateUA) != "" {
		ua = candidateUA
	} else if strings.Contains(p.Originator, "/") || hasInvalidHTTPHeaderCtl(p.Originator) || hasInvalidHTTPHeaderCtl(p.UASuffix) {
		ua = p.Originator
	}
	pairOriginator, pairedUA, ok := openai.PairCodexClientIdentity(ua)
	if !ok || openai.CodexUserAgentVersion(pairedUA) == "" {
		if pairOriginator, pairedUA, ok = openai.PairCodexClientIdentity(buildCodexCLIUserAgent(version)); !ok {
			pairOriginator, pairedUA = openai.CodexCLIOriginator, codexCLIUserAgent
		}
	}
	pairOriginator, pairedUA, _ = openai.NormalizeCodexClientIdentityToCLI(pairOriginator, pairedUA)
	// 生效版本只有一个来源：auto_sync 版本链（面板覆写 → 自动同步 → 内置常量）。
	// UA 与 version 头由此同源派生，模板 suffix 里的陈旧版本段被重建。
	if rebuilt := openai.SetCodexUserAgentVersion(pairedUA, version); rebuilt != "" {
		pairedUA = rebuilt
	}
	return codexOutboundIdentity{userAgent: pairedUA, originator: pairOriginator, version: version}
}

// identityProfileVersion 按版本来源解析生效版本：
// manual 冻结模板值；builtin 用编译期常量；auto_sync 实时读版本链
// （面板覆写 → 自动同步 → 内置常量，见 SettingService.GetOpenAICodexClientVersion）。
// 版本解析失败或低于上游门槛（低于则上游 404，issue #3901）时回退编译期常量。
func identityProfileVersion(p *model.OpenAIIdentityProfile, fallback *model.OpenAIIdentityProfile) string {
	switch p.VersionSource {
	case model.OpenAIIdentityProfileVersionBuiltin:
		return codexCLIVersion
	case model.OpenAIIdentityProfileVersionManual:
		if v := NormalizeCodexClientVersion(p.ClientVersion); v != "" && CompareVersions(v, codexUpstreamMinVersion) >= 0 {
			return v
		}
		return codexCLIVersion
	default: // auto_sync
		resolver := codexVersionResolverSnapshot()
		if resolver != nil {
			// 解析器返回值可能是纯版本号，也可能是完整 Codex UA（兼容测试与
			// 旧调用方传完整 UA 的形态）；统一提取版本段再校验。
			raw := strings.TrimSpace(resolver())
			if slash := strings.IndexByte(raw, '/'); slash >= 0 {
				raw = openai.CodexUserAgentVersion(raw)
			}
			if v := NormalizeCodexClientVersion(raw); v != "" && CompareVersions(v, codexUpstreamMinVersion) >= 0 {
				return v
			}
		}
		return codexCLIVersion
	}
}

// codexCanonicalVersionResolver 读取 auto_sync 版本链。由 ProvideSettingService
// 注入（与身份模板解析器同一装配点）；未注入时回退内置常量。
var (
	codexCanonicalVersionMu       sync.RWMutex
	codexCanonicalVersionResolver func() string
)

// SetCodexCanonicalVersionResolver 注入 auto_sync 版本链解析器。
func SetCodexCanonicalVersionResolver(resolver func() string) {
	codexCanonicalVersionMu.Lock()
	defer codexCanonicalVersionMu.Unlock()
	codexCanonicalVersionResolver = resolver
}

func codexVersionResolverSnapshot() func() string {
	codexCanonicalVersionMu.RLock()
	defer codexCanonicalVersionMu.RUnlock()
	return codexCanonicalVersionResolver
}

// ensureCodexIdentityHeaders 补齐 OAuth（ChatGPT 内部接口）出站请求所需的 Codex 身份头。
// 已有 User-Agent 与 version 保持不变，交给紧随其后的 enforceCodexIdentityHeaders 收口。
func ensureCodexIdentityHeaders(h http.Header) {
	if h == nil {
		return
	}
	identity := resolveCodexOutboundIdentity(nil)
	if strings.TrimSpace(h.Get("user-agent")) == "" {
		h.Set("user-agent", identity.userAgent)
	}
	if strings.TrimSpace(h.Get("originator")) == "" {
		h.Set("originator", identity.originator)
	}
	if strings.TrimSpace(h.Get("version")) == "" {
		h.Set("version", identity.version)
	}
	h.Set("OpenAI-Beta", "responses=experimental")
}

// applyOpenAICodexProbeHeaders 为合成探测请求补齐 Codex 身份和引擎指纹。
func applyOpenAICodexProbeHeaders(h http.Header) {
	if h == nil {
		return
	}
	ensureCodexIdentityHeaders(h)
	h.Set("X-Codex-Window-ID", uuid.NewString())
}

// enforceCodexIdentityHeaders 收口 OAuth（ChatGPT 内部接口）出站请求的客户端身份头。
// 见 enforceCodexIdentityHeadersWithAccount；无账号句柄的探测路径使用本函数。
func enforceCodexIdentityHeaders(h http.Header) {
	enforceCodexIdentityHeadersWithAccount(h, nil)
}

// enforceCodexIdentityHeadersWithAccount 按账号绑定的身份模板强制统一 OAuth 出站身份：
// User-Agent / originator / version 一律改写为模板声明的身份，客户端自报身份不参与
// 构造。上游会按客户端身份进行风控分层，命中风险身份的请求会拿到 HTTP 200 +
// 流内 server_is_overloaded；统一出口可确保没有请求带着第三方或陈旧身份出站，
// 也天然满足 originator 与 UA 首段配套的上游校验（issue #3901）。
//
// account 为 nil 时使用全局默认模板。账号句柄只决定绑定模板与全局默认的先后，
// 模板查找本身走进程级解析器（与模板服务同源缓存），无句柄的探测路径同样收口。
//
// 强制统一被 gateway.disable_codex_identity_enforcement 关闭时，退回「按最终 User-Agent 配对
// originator + version 门槛校正」的收口语义，供上游策略变动时回滚。
//
// 仅对携带 originator 的请求生效：compat 桥接等非 ChatGPT 内部接口路径会显式删除 originator，
// 不应被补回。需要从缺失身份头恢复的调用方应先调用 ensureCodexIdentityHeaders。
// 必须在所有 User-Agent 改写之后调用。
func enforceCodexIdentityHeadersWithAccount(h http.Header, account *Account) {
	enforceCodexIdentityHeadersForGateway(h, account, false)
}

// enforceCodexIdentityHeadersForGateway 在网关出站路径收口 Codex 身份头：
//   - 账号显式绑定了身份模板时，以绑定模板为准（不再被旧 credentials.user_agent 覆盖）；
//   - 未绑定模板时，兼容账号旧 credentials.user_agent（除非开启 ForceCodexCLI 强制规范身份）。
func enforceCodexIdentityHeadersForGateway(h http.Header, account *Account, forceCodexCLI bool) {
	if h == nil || h.Get("originator") == "" {
		return
	}
	if !codexIdentityEnforcement.Load() {
		pairCodexIdentityHeaders(h)
		return
	}
	bound := accountBoundOpenAIIdentityProfile(account)
	profile := bound
	if profile == nil {
		profile = resolveOpenAIIdentityProfile()
	}
	candidateUA := ""
	if bound == nil && !forceCodexCLI && account != nil {
		candidateUA = account.GetOpenAIUserAgent()
	}
	identity := resolveCodexOutboundIdentityWithCandidate(profile, candidateUA)
	h.Set("user-agent", identity.userAgent)
	h.Set("originator", identity.originator)
	h.Set("version", identity.version)
}

func hasInvalidHTTPHeaderCtl(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < 0x20 && c != '\t') || c == 0x7f {
			return true
		}
	}
	return false
}

func accountBoundOpenAIIdentityProfile(account *Account) *model.OpenAIIdentityProfile {
	if account == nil {
		return nil
	}
	id := account.GetOpenAIIdentityProfileID()
	if id <= 0 {
		return nil
	}
	return openAIIdentityProfileByBoundID(id)
}

// resolveOpenAIIdentityProfileForAccount 账号句柄 → 绑定模板 → 全局默认模板。
// 绑定 ID 命中进程级模板缓存（OpenAIIdentityProfileService 注入）即用绑定模板，
// 否则退回全局默认。缓存未注入（装配前 / 测试）时直接走全局默认。
func resolveOpenAIIdentityProfileForAccount(account *Account) *model.OpenAIIdentityProfile {
	if p := accountBoundOpenAIIdentityProfile(account); p != nil {
		return p
	}
	return resolveOpenAIIdentityProfile()
}

// openAIIdentityProfileByBoundID 从进程级模板缓存按绑定 ID 取模板。
// 由 OpenAIIdentityProfileService 装配时注入；未注入时返回 nil。
var (
	openAIIdentityProfileBoundMu sync.RWMutex
	openAIIdentityProfileBoundFn func(id int64) *model.OpenAIIdentityProfile
)

// SetOpenAIIdentityProfileBoundResolver 注入绑定模板缓存查找器。
func SetOpenAIIdentityProfileBoundResolver(resolver func(id int64) *model.OpenAIIdentityProfile) {
	openAIIdentityProfileBoundMu.Lock()
	defer openAIIdentityProfileBoundMu.Unlock()
	openAIIdentityProfileBoundFn = resolver
}

func openAIIdentityProfileByBoundID(id int64) *model.OpenAIIdentityProfile {
	openAIIdentityProfileBoundMu.RLock()
	resolver := openAIIdentityProfileBoundFn
	openAIIdentityProfileBoundMu.RUnlock()
	if resolver == nil {
		return nil
	}
	return resolver(id)
}

// pairCodexIdentityHeaders 是关闭强制统一后的兜底收口：保留客户端真实身份，
// 仅保证 originator 与最终 User-Agent 首段配套、version 不低于上游门槛（issue #3901）。
func pairCodexIdentityHeaders(h http.Header) {
	originator, pairedUA, ok := openai.PairCodexClientIdentity(h.Get("user-agent"))
	if !ok {
		identity := resolveCodexOutboundIdentity(nil)
		originator, pairedUA = identity.originator, identity.userAgent
		h.Set("version", identity.version)
	}
	h.Set("user-agent", pairedUA)
	h.Set("originator", originator)
	if v := strings.TrimSpace(h.Get("version")); v != "" && CompareVersions(v, codexUpstreamMinVersion) < 0 {
		h.Set("version", resolveCodexOutboundIdentity(nil).version)
	}
}
