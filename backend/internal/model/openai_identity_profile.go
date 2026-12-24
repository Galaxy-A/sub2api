package model

import (
	"encoding/json"
	"strings"
	"time"
)

// OpenAI 身份模板作用域：global 参与全局默认竞争（唯一 is_default 生效），
// account 只能被账号 extra 单值绑定。
const (
	OpenAIIdentityProfileScopeGlobal  = "global"
	OpenAIIdentityProfileScopeAccount = "account"
)

// OpenAI 身份模板身份模式：codex 走 Codex 官方身份配对收口（originator +
// UA 首段 + version 三元组），custom 为私有自定义（originator 与 UA 完全由
// 模板声明，不再要求官方 Codex 形态）。
const (
	OpenAIIdentityProfileModeCodex  = "codex"
	OpenAIIdentityProfileModeCustom = "custom"
)

// OpenAI 身份模板版本来源：manual 冻结 client_version；auto_sync 实时读
// 版本链（面板覆写 → 自动同步 → 内置常量）；builtin 编译期常量。
const (
	OpenAIIdentityProfileVersionManual   = "manual"
	OpenAIIdentityProfileVersionAutoSync = "auto_sync"
	OpenAIIdentityProfileVersionBuiltin  = "builtin"
)

// OpenAI 身份模板指纹收敛模式（与账号 extra 的 codex_fingerprint_mode 同义）。
const (
	OpenAIIdentityProfileFingerprintOff     = "off"
	OpenAIIdentityProfileFingerprintDevice  = "device"
	OpenAIIdentityProfileFingerprintSession = "session"
	OpenAIIdentityProfileFingerprintFull    = "full"
)

// OpenAIIdentityProfile 是 OpenAI 客户端身份伪装模板。
// 出站身份解析链：账号绑定模板 → 全局默认模板 → 紧急内置兜底。
type OpenAIIdentityProfile struct {
	ID                int64           `json:"id"`
	Name              string          `json:"name"`
	Scope             string          `json:"scope"`
	IsDefault         bool            `json:"is_default"`
	IsBuiltin         bool            `json:"is_builtin"`
	IdentityMode      string          `json:"identity_mode"`
	Originator        string          `json:"originator"`
	ClientVersion     string          `json:"client_version"`
	UASuffix          string          `json:"ua_suffix"`
	UATrailer         string          `json:"ua_trailer"`
	VersionSource     string          `json:"version_source"`
	DeviceID          string          `json:"device_id"`
	FingerprintMode   string          `json:"fingerprint_mode"`
	IdentityNamespace string          `json:"identity_namespace"`
	TLSProfileID      *int64          `json:"tls_profile_id"`
	Description       string          `json:"description"`
	ExtraJSON         json.RawMessage `json:"extra_json"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

// Validate 校验模板配置的有效性。管理面板 / API 输入是本结构的主要信任边界。
func (p *OpenAIIdentityProfile) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return &ValidationError{Field: "name", Message: "name is required"}
	}
	if len(p.Name) > 128 {
		return &ValidationError{Field: "name", Message: "name must be at most 128 characters"}
	}
	switch p.Scope {
	case OpenAIIdentityProfileScopeGlobal, OpenAIIdentityProfileScopeAccount:
	default:
		return &ValidationError{Field: "scope", Message: "scope must be global or account"}
	}
	switch p.IdentityMode {
	case OpenAIIdentityProfileModeCodex, OpenAIIdentityProfileModeCustom:
	default:
		return &ValidationError{Field: "identity_mode", Message: "identity_mode must be codex or custom"}
	}
	switch p.VersionSource {
	case OpenAIIdentityProfileVersionManual, OpenAIIdentityProfileVersionAutoSync, OpenAIIdentityProfileVersionBuiltin:
	default:
		return &ValidationError{Field: "version_source", Message: "version_source must be manual, auto_sync or builtin"}
	}
	switch p.FingerprintMode {
	case OpenAIIdentityProfileFingerprintOff, OpenAIIdentityProfileFingerprintDevice,
		OpenAIIdentityProfileFingerprintSession, OpenAIIdentityProfileFingerprintFull:
	default:
		return &ValidationError{Field: "fingerprint_mode", Message: "fingerprint_mode must be off, device, session or full"}
	}
	if p.VersionSource == OpenAIIdentityProfileVersionManual && strings.TrimSpace(p.ClientVersion) == "" {
		return &ValidationError{Field: "client_version", Message: "client_version is required when version_source is manual"}
	}
	if p.IdentityMode == OpenAIIdentityProfileModeCustom && strings.TrimSpace(p.Originator) == "" {
		return &ValidationError{Field: "originator", Message: "originator is required in custom mode"}
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"name", p.Name},
		{"originator", p.Originator},
		{"client_version", p.ClientVersion},
		{"ua_suffix", p.UASuffix},
		{"ua_trailer", p.UATrailer},
		{"device_id", p.DeviceID},
		{"identity_namespace", p.IdentityNamespace},
	} {
		if strings.ContainsAny(field.value, "\r\n\x00") {
			return &ValidationError{Field: field.name, Message: field.name + " must not contain control characters"}
		}
	}
	return nil
}
