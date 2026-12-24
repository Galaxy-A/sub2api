package service

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/stretchr/testify/require"
)

func TestCanonicalCodexIdentityValidatesBeforeTrimming(t *testing.T) {
	openAIIdentityProfileMu.RLock()
	previous := openAIIdentityProfileResolver
	openAIIdentityProfileMu.RUnlock()
	t.Cleanup(func() { SetOpenAIIdentityProfileResolver(previous) })

	// 旧全局 setting 的 UA 经启动导入进模板 Originator 字段；
	// 非法字节（CRLF / NUL）由 PairCodexClientIdentity 拒绝后回退内置身份。
	for _, raw := range []string{
		"\ncodex-tui/0.200.1 (Windows)",
		"codex-tui/0.200.1 (Windows)\n",
		"codex-tui/0.200.1 bad\x00",
	} {
		SetOpenAIIdentityProfileResolver(func() *model.OpenAIIdentityProfile {
			return &model.OpenAIIdentityProfile{
				Originator:      raw,
				UASuffix:        codexCLIUserAgentSuffix,
				VersionSource:   model.OpenAIIdentityProfileVersionAutoSync,
				FingerprintMode: model.OpenAIIdentityProfileFingerprintOff,
			}
		})
		identity := resolveCodexOutboundIdentity(nil)
		require.Equal(t, codexCLIUserAgent, identity.userAgent)
		require.Equal(t, codexCLIVersion, identity.version)
	}

	SetOpenAIIdentityProfileResolver(nil)
	identity := resolveCodexOutboundIdentity(&model.OpenAIIdentityProfile{
		Originator:      "codex_cli_rs/0.145.2 (Windows)\n",
		UASuffix:        codexCLIUserAgentSuffix,
		VersionSource:   model.OpenAIIdentityProfileVersionAutoSync,
		FingerprintMode: model.OpenAIIdentityProfileFingerprintOff,
	})
	require.Equal(t, codexCLIUserAgent, identity.userAgent)
}
