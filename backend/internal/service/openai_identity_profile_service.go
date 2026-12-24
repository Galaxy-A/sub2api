package service

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/model"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
)

// OpenAI 身份模板是低基数配置表（global 默认 + account 绑定），
// 与 TLS 指纹模板同类的进程级单实例：CRUD 直接 reload 本地缓存，
// 热路径只读内存，不触库。
const (
	// OpenAIIdentityProfileBuiltinDefaultName 内置默认模板名。启动幂等导入，
	// 首次创建时吸收旧全局配置（openai_codex_user_agent / openai_codex_client_version），
	// 之后旧 setting 退出运行期身份计算。
	OpenAIIdentityProfileBuiltinDefaultName = "Built-in Codex Identity"
	// openAIIdentityProfileExtraKey 账号 extra 中的绑定键（单值模板 ID）。
	openAIIdentityProfileExtraKey = "openai_identity_profile_id"
)

var (
	ErrOpenAIIdentityProfileNotFound       = infraerrors.NotFound("OPENAI_IDENTITY_PROFILE_NOT_FOUND", "openai identity profile not found")
	ErrOpenAIIdentityProfileNameUsed       = infraerrors.BadRequest("OPENAI_IDENTITY_PROFILE_NAME_USED", "identity profile name already exists")
	ErrOpenAIIdentityProfileInvalid        = infraerrors.BadRequest("OPENAI_IDENTITY_PROFILE_INVALID", "invalid identity profile configuration")
	ErrOpenAIIdentityProfileBuiltin        = infraerrors.BadRequest("OPENAI_IDENTITY_PROFILE_BUILTIN", "built-in identity profile cannot be deleted")
	ErrOpenAIIdentityProfileNoGlobal       = infraerrors.BadRequest("OPENAI_IDENTITY_PROFILE_NOT_GLOBAL", "identity profile is not a global profile")
	ErrOpenAIIdentityProfileNoAccountScope = infraerrors.BadRequest("OPENAI_IDENTITY_PROFILE_NOT_ACCOUNT_SCOPED", "identity profile is not account scoped")
)

// OpenAIIdentityProfileRepository 定义身份模板的数据访问接口（raw SQL 实现，
// 见 repository/openai_identity_profile_repo.go）。
type OpenAIIdentityProfileRepository interface {
	List(ctx context.Context) ([]*model.OpenAIIdentityProfile, error)
	GetByID(ctx context.Context, id int64) (*model.OpenAIIdentityProfile, error)
	GetByName(ctx context.Context, name string) (*model.OpenAIIdentityProfile, error)
	GetGlobalDefault(ctx context.Context) (*model.OpenAIIdentityProfile, error)
	Create(ctx context.Context, p *model.OpenAIIdentityProfile) (*model.OpenAIIdentityProfile, error)
	Update(ctx context.Context, p *model.OpenAIIdentityProfile) (*model.OpenAIIdentityProfile, error)
	Delete(ctx context.Context, id int64) error
	SetDefault(ctx context.Context, id int64) error
	ListByAccountIDs(ctx context.Context, ids []int64) (map[int64]*model.OpenAIIdentityProfile, error)
}

// OpenAIIdentityProfileSettingSource 读取旧全局配置的导入源（仅启动导入用一次，
// 运行期身份计算不再读旧 setting）。由 *SettingService 满足。
type OpenAIIdentityProfileSettingSource interface {
	GetOpenAICodexUserAgent(ctx context.Context) string
	GetOpenAICodexClientVersion(ctx context.Context) string
}

// OpenAIIdentityProfileSettingProbe 只探测旧版本覆写键是否显式配置过
// （决定内置默认模板的 version_source 是 manual 还是 auto_sync）。
// 由 *SettingService 满足；导入探测之外不提供别的用途。
type OpenAIIdentityProfileSettingProbe interface {
	GetOpenAICodexClientVersionOverride(ctx context.Context) (string, bool)
}

// OpenAIIdentityProfileService 管理 OpenAI 客户端身份伪装模板：
// 全局默认唯一生效，账号级由账号 extra 单值绑定。
type OpenAIIdentityProfileService struct {
	repo OpenAIIdentityProfileRepository

	localCache map[int64]*model.OpenAIIdentityProfile
	localMu    sync.RWMutex

	// globalDefault 缓存当前全局默认模板（解析链最后一环），nil 表示无全局默认。
	globalDefault     atomic.Pointer[model.OpenAIIdentityProfile]
	builtinImportOnce sync.Once
}

// NewOpenAIIdentityProfileService 创建服务并从数据库预热缓存，
// 幂等确保内置默认模板存在，最后把默认模板发布为进程级解析器。
func NewOpenAIIdentityProfileService(
	repo OpenAIIdentityProfileRepository,
	settingSource OpenAIIdentityProfileSettingSource,
	settingProbe OpenAIIdentityProfileSettingProbe,
) *OpenAIIdentityProfileService {
	svc := &OpenAIIdentityProfileService{repo: repo}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := svc.reloadFromDB(ctx); err != nil {
		logger.LegacyPrintf("service.openai_identity_profile", "[OpenAIIdentityProfile] startup load failed: %v", err)
	}
	svc.ensureBuiltinDefault(ctx, settingSource, settingProbe)
	svc.publishResolver()
	return svc
}

// --- 启动导入 ---

// ensureBuiltinDefault 幂等确保内置默认模板存在：已存在（按名字判断）即跳过，
// 不存在则吸收旧全局配置创建并设为全局默认。旧 setting 只在这一次导入中
// 被读取，之后退出运行期身份计算。
func (s *OpenAIIdentityProfileService) ensureBuiltinDefault(
	ctx context.Context,
	settingSource OpenAIIdentityProfileSettingSource,
	settingProbe OpenAIIdentityProfileSettingProbe,
) {
	s.builtinImportOnce.Do(func() {
		existing, err := s.repo.GetByName(ctx, OpenAIIdentityProfileBuiltinDefaultName)
		if err != nil {
			logger.LegacyPrintf("service.openai_identity_profile", "[OpenAIIdentityProfile] builtin check failed: %v", err)
			return
		}
		if existing != nil {
			return
		}
		builtin, err := s.buildBuiltinDefault(ctx, settingSource, settingProbe)
		if err != nil {
			logger.LegacyPrintf("service.openai_identity_profile", "[OpenAIIdentityProfile] builtin build failed: %v", err)
			return
		}
		created, err := s.repo.Create(ctx, builtin)
		if err != nil {
			logger.LegacyPrintf("service.openai_identity_profile", "[OpenAIIdentityProfile] builtin create failed: %v", err)
			return
		}
		if err := s.repo.SetDefault(ctx, created.ID); err != nil {
			logger.LegacyPrintf("service.openai_identity_profile", "[OpenAIIdentityProfile] builtin set default failed: %v", err)
		}
		if err := s.reloadFromDB(ctx); err != nil {
			logger.LegacyPrintf("service.openai_identity_profile", "[OpenAIIdentityProfile] builtin reload failed: %v", err)
		}
	})
}

// buildBuiltinDefault 用旧全局配置拼出内置默认模板：
//   - originator / UA 形态来自旧 setting openai_codex_user_agent；
//   - 版本来源：旧 openai_codex_client_version 有显式覆写 → manual（冻结该值），
//     否则 auto_sync（运行期跟随版本链）；
//   - version_source=auto_sync 时 client_version 填当前解析值，仅作展示占位。
func (s *OpenAIIdentityProfileService) buildBuiltinDefault(
	ctx context.Context,
	settingSource OpenAIIdentityProfileSettingSource,
	settingProbe OpenAIIdentityProfileSettingProbe,
) (*model.OpenAIIdentityProfile, error) {
	p := &model.OpenAIIdentityProfile{
		Name:            OpenAIIdentityProfileBuiltinDefaultName,
		Scope:           model.OpenAIIdentityProfileScopeGlobal,
		IsBuiltin:       true,
		IdentityMode:    model.OpenAIIdentityProfileModeCodex,
		UASuffix:        codexCLIUserAgentSuffix,
		UATrailer:       "",
		VersionSource:   model.OpenAIIdentityProfileVersionAutoSync,
		DeviceID:        "",
		FingerprintMode: model.OpenAIIdentityProfileFingerprintOff,
		Description:     "内置默认身份模板（启动幂等导入，吸收旧全局配置后不再删除）",
	}

	if settingSource != nil {
		p.Originator, p.UASuffix = splitCodexLegacyUserAgent(settingSource.GetOpenAICodexUserAgent(ctx))
		if strings.ContainsAny(p.Originator, "\r\n\x00") || strings.ContainsAny(p.UASuffix, "\r\n\x00") {
			p.Originator, p.UASuffix = openai.CodexCLIOriginator, codexCLIUserAgentSuffix
		}
	}

	override, hasOverride := "", false
	if settingProbe != nil {
		override, hasOverride = settingProbe.GetOpenAICodexClientVersionOverride(ctx)
	}
	if hasOverride && strings.TrimSpace(override) != "" {
		p.VersionSource = model.OpenAIIdentityProfileVersionManual
		p.ClientVersion = override
	} else if settingSource != nil {
		p.ClientVersion = settingSource.GetOpenAICodexClientVersion(ctx)
	}

	if err := p.Validate(); err != nil {
		return nil, err
	}
	return p, nil
}

// splitCodexLegacyUserAgent 把旧 setting 的完整 UA 拆回 originator + UA 后缀。
// 形态 {originator}/{version} {suffix}；拆不开（非规范形态）时整串进 originator。
func splitCodexLegacyUserAgent(ua string) (originator, suffix string) {
	// CRLF / NUL 注入的 UA 不拆：整串进 originator，由 resolveCodexOutboundIdentity
	// 的完整 UA 路径交给 PairCodexClientIdentity 校验原始字节后回退规范身份。
	// 拆分前 TrimSpace 会吞掉首尾换行，让污染绕过校验。
	if strings.ContainsAny(ua, "\r\n\x00") {
		return ua, codexCLIUserAgentSuffix
	}
	ua = strings.TrimSpace(ua)
	if ua == "" {
		return openai.CodexCLIOriginator, codexCLIUserAgentSuffix
	}
	slash := strings.Index(ua, "/")
	if slash <= 0 || slash+1 >= len(ua) {
		return ua, codexCLIUserAgentSuffix
	}
	originator = ua[:slash]
	rest := ua[slash+1:]
	// rest = {version}{suffix}；suffix 以首个空格开始，没有空格则无后缀。
	space := strings.Index(rest, " ")
	if space < 0 {
		return originator, codexCLIUserAgentSuffix
	}
	return originator, rest[space:]
}

// --- CRUD ---

// List 返回全部模板（管理面板用）。
func (s *OpenAIIdentityProfileService) List(ctx context.Context) ([]*model.OpenAIIdentityProfile, error) {
	return s.repo.List(ctx)
}

// GetByID 按 ID 返回模板，不存在返回 nil。
func (s *OpenAIIdentityProfileService) GetByID(ctx context.Context, id int64) (*model.OpenAIIdentityProfile, error) {
	return s.repo.GetByID(ctx, id)
}

// Create 创建模板。global 模板带 IsDefault 时经 SetDefault 事务保证全局唯一。
func (s *OpenAIIdentityProfileService) Create(ctx context.Context, p *model.OpenAIIdentityProfile) (*model.OpenAIIdentityProfile, error) {
	p.ID = 0
	p.IsBuiltin = false
	created, err := s.create(ctx, p)
	if err != nil {
		return nil, err
	}
	s.refreshAfterMutation(ctx)
	return created, nil
}

func (s *OpenAIIdentityProfileService) create(ctx context.Context, p *model.OpenAIIdentityProfile) (*model.OpenAIIdentityProfile, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	// 仅在显式请求默认或当前尚无全局默认时提升为默认，避免新建第二个 global 模板
	// 无条件抢占现有默认位；提升经 SetDefault 事务完成，避免撞部分唯一索引。
	wantDefault := p.Scope == model.OpenAIIdentityProfileScopeGlobal && (p.IsDefault || s.GlobalDefault() == nil)
	p.IsDefault = false
	created, err := s.repo.Create(ctx, p)
	if err != nil {
		return nil, mapOpenAIIdentityProfileWriteError(err)
	}
	if wantDefault {
		if err := s.repo.SetDefault(ctx, created.ID); err != nil {
			return nil, err
		}
		created.IsDefault = true
	}
	return created, nil
}

// Update 整体更新模板。名字/作用域/默认标记变化均按 Create 的同一套规则收口。
func (s *OpenAIIdentityProfileService) Update(ctx context.Context, p *model.OpenAIIdentityProfile) (*model.OpenAIIdentityProfile, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	existing, err := s.repo.GetByID(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrOpenAIIdentityProfileNotFound
	}
	p.IsBuiltin = existing.IsBuiltin
	// builtin 模板不可改名/改作用域，避免管理入口意外破坏启动导入的锚点。
	if existing.IsBuiltin {
		p.Name = existing.Name
		p.Scope = existing.Scope
	}
	// 与 create 同理：提升经 SetDefault 事务完成，UPDATE 写入时 is_default 先归 false。
	// 默认位由 SetDefault 显式操作（PUT /:id/default）管理：编辑任意 global 模板
	// 不得篡夺默认位，只有当前已是默认（或 global → global 原样）才保持。
	wantDefault := p.Scope == model.OpenAIIdentityProfileScopeGlobal && existing.IsDefault
	p.IsDefault = false

	updated, err := s.repo.Update(ctx, p)
	if err != nil {
		return nil, mapOpenAIIdentityProfileWriteError(err)
	}
	if wantDefault {
		if err := s.repo.SetDefault(ctx, updated.ID); err != nil {
			return nil, err
		}
		updated.IsDefault = true
	} else if existing.Scope == model.OpenAIIdentityProfileScopeGlobal {
		// global → account 降级：旧默认让位给仍是 global 的模板（没有则留空）。
		if err := s.repromoteDefault(ctx); err != nil {
			logger.LegacyPrintf("service.openai_identity_profile", "[OpenAIIdentityProfile] repromote default after update failed: %v", err)
		}
	}
	s.refreshAfterMutation(ctx)
	return updated, nil
}

// repromoteDefault 在默认模板降级出 global 作用域后，把剩余 global 模板中
// 名字最小的一座重新设为默认，保证全局默认始终存在。
func (s *OpenAIIdentityProfileService) repromoteDefault(ctx context.Context) error {
	profiles, err := s.repo.List(ctx)
	if err != nil {
		return err
	}
	for _, p := range profiles {
		if p != nil && p.Scope == model.OpenAIIdentityProfileScopeGlobal {
			if err := s.repo.SetDefault(ctx, p.ID); err != nil {
				return err
			}
			return nil
		}
	}
	return nil
}

// Delete 删除模板（内置默认不可删）。绑定该模板的账号 extra 键由账号侧
// 下次保存自然清理，此处不做级联。
func (s *OpenAIIdentityProfileService) Delete(ctx context.Context, id int64) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrOpenAIIdentityProfileNotFound
	}
	if existing.IsBuiltin {
		return ErrOpenAIIdentityProfileBuiltin
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	if existing.IsDefault {
		if err := s.repromoteDefault(ctx); err != nil {
			return err
		}
	}
	s.refreshAfterMutation(ctx)
	return nil
}

// SetDefault 把 id 设为全局默认模板。
func (s *OpenAIIdentityProfileService) SetDefault(ctx context.Context, id int64) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrOpenAIIdentityProfileNotFound
	}
	if existing.Scope != model.OpenAIIdentityProfileScopeGlobal {
		return ErrOpenAIIdentityProfileNoGlobal
	}
	if err := s.repo.SetDefault(ctx, id); err != nil {
		return err
	}
	s.refreshAfterMutation(ctx)
	return nil
}

// refreshAfterMutation 在任何写路径后重读缓存。
func (s *OpenAIIdentityProfileService) refreshAfterMutation(ctx context.Context) {
	if err := s.reloadFromDB(ctx); err != nil {
		logger.LegacyPrintf("service.openai_identity_profile", "[OpenAIIdentityProfile] reload after mutation failed: %v", err)
	}
	s.publishResolver()
}

func mapOpenAIIdentityProfileWriteError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if strings.Contains(msg, "uq_openai_identity_profile_name") {
		return ErrOpenAIIdentityProfileNameUsed
	}
	return err
}

// --- 热路径：解析 ---

// ResolveForAccount 按「账号绑定模板 → 全局默认模板」解析身份模板。
// 两者都缺失时返回 nil，由调用方退回编译期内置兜底。
func (s *OpenAIIdentityProfileService) ResolveForAccount(account *Account) *model.OpenAIIdentityProfile {
	if account != nil {
		if id := account.GetOpenAIIdentityProfileID(); id > 0 {
			s.localMu.RLock()
			p, ok := s.localCache[id]
			s.localMu.RUnlock()
			if ok && p != nil {
				return p
			}
		}
	}
	return s.GlobalDefault()
}

// GlobalDefault 返回当前全局默认模板（无则 nil）。
func (s *OpenAIIdentityProfileService) GlobalDefault() *model.OpenAIIdentityProfile {
	return s.globalDefault.Load()
}

// GetByAccountID 按绑定 ID 从缓存取模板（账号保存校验用），不存在返回 nil。
func (s *OpenAIIdentityProfileService) GetByAccountID(id int64) *model.OpenAIIdentityProfile {
	if id <= 0 {
		return nil
	}
	s.localMu.RLock()
	p, ok := s.localCache[id]
	s.localMu.RUnlock()
	if !ok {
		return nil
	}
	return p
}

// --- 进程级解析器 ---

// publishResolver 把当前全局默认模板与绑定模板缓存发布为进程级解析器。
// 与版本解析器同一模式：热路径纯函数收口点拿不到服务实例，
// 由持有服务的地方发布进程级快照。
func (s *OpenAIIdentityProfileService) publishResolver() {
	SetOpenAIIdentityProfileResolver(func() *model.OpenAIIdentityProfile {
		return s.GlobalDefault()
	})
	SetOpenAIIdentityProfileBoundResolver(s.GetByAccountID)
}

// reloadFromDB 重读全表并重建缓存与全局默认指针。
func (s *OpenAIIdentityProfileService) reloadFromDB(ctx context.Context) error {
	profiles, err := s.repo.List(ctx)
	if err != nil {
		return err
	}

	m := make(map[int64]*model.OpenAIIdentityProfile, len(profiles))
	var fallback *model.OpenAIIdentityProfile
	for _, p := range profiles {
		if p == nil {
			continue
		}
		m[p.ID] = p
		if p.Scope == model.OpenAIIdentityProfileScopeGlobal && p.IsDefault {
			fallback = p
		}
	}

	s.localMu.Lock()
	s.localCache = m
	s.localMu.Unlock()
	s.globalDefault.Store(fallback)
	return nil
}
