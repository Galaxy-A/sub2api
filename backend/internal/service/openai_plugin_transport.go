package service

import (
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
)

// resolveOpenAIAccountTLSProfile 解析账号身份模板绑定的 TLS 指纹 profile。
// 仅 OpenAI Codex 协议账号且模板声明 tls_profile_id 时生效；未绑定或模板
// 未声明返回 nil，走普通 Do 路径（与账号级 enable_tls_fingerprint 的
// Anthropic 门禁相互独立）。
func resolveOpenAIAccountTLSProfile(account *Account, service *TLSFingerprintProfileService) *tlsfingerprint.Profile {
	if account == nil || service == nil || !account.UsesOpenAICodexProtocol() {
		return nil
	}
	p := resolveOpenAIIdentityProfileForAccount(account)
	if p == nil || p.TLSProfileID == nil || *p.TLSProfileID <= 0 {
		return nil
	}
	return service.GetProfileByID(*p.TLSProfileID)
}

func (s *OpenAIGatewayService) SetPluginManager(manager *PluginManager) {
	s.pluginManager = manager
}

// doOpenAIUpstream 只在 OpenAI OAuth 能力绑定已启用时把真实请求交给插件。
// 插件返回标准 http.Response，响应解析、错误映射、SSE 和计费仍由现有核心链处理。
func (s *OpenAIGatewayService) doOpenAIUpstream(request *http.Request, proxyURL string, account *Account) (*http.Response, error) {
	if s.pluginManager != nil {
		response, handled, err := s.pluginManager.RoundTripOpenAIOAuth(request.Context(), request, proxyURL, account)
		if handled {
			return response, err
		}
	}
	// Compress only what goes over the wire, after every step that reads or
	// rewrites the body (including plugins) has run.
	if err := applyCodexRequestCompression(request, account); err != nil {
		return nil, err
	}
	if profile := resolveOpenAIAccountTLSProfile(account, s.tlsFPProfileService); profile != nil {
		return s.httpUpstream.DoWithTLS(request, proxyURL, account.ID, account.Concurrency, profile)
	}
	return s.httpUpstream.Do(request, proxyURL, account.ID, account.Concurrency)
}

// doOpenAIAccountTestUpstream 让 OpenAI OAuth 账号测试与真实转发使用同一插件路径。
// API Key 和未命中插件的账号保持各自原有的 HTTPUpstream 行为。
func (s *AccountTestService) doOpenAIAccountTestUpstream(
	request *http.Request,
	proxyURL string,
	account *Account,
	useTLSFallback bool,
) (*http.Response, error) {
	if s.pluginManager != nil {
		response, handled, err := s.pluginManager.RoundTripOpenAIOAuth(request.Context(), request, proxyURL, account)
		if handled {
			return response, err
		}
	}
	if profile := resolveOpenAIAccountTLSProfile(account, s.tlsFPProfileService); profile != nil {
		return s.httpUpstream.DoWithTLS(request, proxyURL, account.ID, account.Concurrency, profile)
	}
	if useTLSFallback {
		return s.httpUpstream.DoWithTLS(
			request,
			proxyURL,
			account.ID,
			account.Concurrency,
			s.tlsFPProfileService.ResolveTLSProfile(account),
		)
	}
	return s.httpUpstream.Do(request, proxyURL, account.ID, account.Concurrency)
}
