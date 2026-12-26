package service

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	lmfpd "github.com/Ikaleio/dubias/sdk/go"
	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/klauspost/compress/zstd"
	"github.com/tidwall/gjson"
)

const dubiasTTL = 6 * time.Hour

var dubiasSources = []string{"https://cdn.jsdmirror.com/npm/lmfpd-data@latest/", "https://lm.ikale.io/data/"}

type DubiasService struct {
	repo                DubiasRepository
	monitorService      *ChannelMonitorService
	accountRepo         AccountRepository
	proxyRepo           ProxyRepository
	httpUpstream        HTTPUpstream
	tlsFPService        *TLSFingerprintProfileService
	claudeTokenProvider *ClaudeTokenProvider
	openAITokenProvider *OpenAITokenProvider
	geminiTokenProvider *GeminiTokenProvider
	grokTokenProvider   *GrokTokenProvider

	bankMu      sync.RWMutex
	refreshMu   sync.Mutex
	detector    *lmfpd.Detector
	bank        *DubiasBankInfo
	checkedAt   time.Time
	tokenizerMu sync.Mutex
	tokenizer   json.RawMessage
	tokenizerAt time.Time
	running     sync.Map
	lifecycleMu sync.Mutex
	cancel      context.CancelFunc
	wg          sync.WaitGroup
}

func dubiasCachePath(name string) (string, error) {
	dir := filepath.Join(os.TempDir(), "sub2api-dubias")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

func readDubiasBank(path string, detector *lmfpd.Detector) (*DubiasBankInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var size uint32
	if err := binary.Read(f, binary.LittleEndian, &size); err != nil {
		return nil, err
	}
	var bank DubiasBankInfo
	// Decode the SDK bundle header only; never retain the detector binary or counts here.
	if err := json.NewDecoder(io.LimitReader(f, int64(size))).Decode(&bank); err != nil {
		return nil, err
	}
	if bank.BuiltAt != detector.BuiltAt() || len(bank.Models) == 0 {
		return nil, errors.New("inconsistent Dubias bank metadata")
	}
	bank.ModelCount = len(bank.Models)
	return &bank, nil
}

func (s *DubiasService) loadDetector(ctx context.Context, force bool) (*lmfpd.Detector, *DubiasBankInfo, error) {
	cached := func() (*lmfpd.Detector, *DubiasBankInfo, time.Time) {
		s.bankMu.RLock()
		defer s.bankMu.RUnlock()
		return s.detector, s.bank, s.checkedAt
	}
	if d, b, t := cached(); !force && d != nil && time.Since(t) < dubiasTTL {
		return d, b, nil
	}
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	old, bank, checked := cached()
	if !force && old != nil && time.Since(checked) < dubiasTTL {
		return old, bank, nil
	}
	path, err := dubiasCachePath("lmfpd-data.bin")
	if err != nil {
		return nil, nil, err
	}
	opts := lmfpd.LoadOptions{Sources: dubiasSources, Cache: path, TTL: dubiasTTL}
	info, statErr := os.Stat(path)
	// Load normally serves stale data while refreshing in the background. Stage a cold
	// load for refresh so that metadata and scoring switch builds together.
	if force || (statErr == nil && time.Since(info.ModTime()) >= dubiasTTL) {
		dir, err := os.MkdirTemp(filepath.Dir(path), "refresh-")
		if err != nil {
			return nil, nil, err
		}
		opts.Cache = filepath.Join(dir, "lmfpd-data.bin")
		defer func() { _ = os.Remove(opts.Cache); _ = os.Remove(dir) }()
	}
	d, err := lmfpd.Load(ctx, opts)
	if err != nil {
		if !force && old != nil && ctx.Err() == nil {
			slog.Debug("Dubias refresh failed; retaining cached bank", "error", err)
			return old, bank, nil
		}
		if force || statErr != nil || ctx.Err() != nil {
			return nil, nil, err
		}
		// A restart during an outage can still use a previously validated local build.
		d, err = lmfpd.Load(ctx, lmfpd.LoadOptions{Sources: dubiasSources, Cache: path, TTL: 1<<63 - 1})
		if err != nil {
			return nil, nil, err
		}
	} else if opts.Cache != path {
		if err := os.Rename(opts.Cache, path); err != nil {
			return nil, nil, err
		}
	}
	bank, err = readDubiasBank(path, d)
	if err != nil {
		return nil, nil, err
	}
	info, err = os.Stat(path)
	if err != nil {
		return nil, nil, err
	}
	s.bankMu.Lock()
	s.detector, s.bank, s.checkedAt = d, bank, info.ModTime()
	s.bankMu.Unlock()
	return d, bank, nil
}

func (s *DubiasService) GetBankInfo(ctx context.Context, refresh bool) (*DubiasBankInfo, error) {
	_, bank, err := s.loadDetector(ctx, refresh)
	return bank, err
}

const dubiasTokenizerLimit = 32 << 20

func fetchDubiasData(ctx context.Context, address string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	resp, err := dubiasDataClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Dubias data: HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, dubiasTokenizerLimit+1))
}

func downloadDubiasTokenizer(ctx context.Context) ([]byte, error) {
	data, err := fetchDubiasData(ctx, "https://cdn.jsdmirror.com/npm/lmfpd@latest/data/tokenizer_bank.json")
	if err == nil && validDubiasTokenizer(data) {
		return data, nil
	}
	manifest, err := fetchDubiasData(ctx, dubiasSources[1]+"manifest.json")
	if err != nil {
		return nil, err
	}
	file := gjson.GetBytes(manifest, `files.tokenizer_bank\.json`)
	var compressed bytes.Buffer
	for _, part := range file.Get("parts").Array() {
		chunk, err := fetchDubiasData(ctx, dubiasSources[1]+"chunks/"+url.PathEscape(part.String()))
		if err != nil {
			return nil, err
		}
		if compressed.Len()+len(chunk) > dubiasTokenizerLimit {
			return nil, errors.New("Dubias tokenizer archive too large")
		}
		compressed.Write(chunk)
	}
	if compressed.Len() == 0 {
		return nil, errors.New("missing Dubias tokenizer chunks")
	}
	decoder, err := zstd.NewReader(&compressed, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(64<<20))
	if err != nil {
		return nil, err
	}
	defer decoder.Close()
	data, err = io.ReadAll(io.LimitReader(decoder, dubiasTokenizerLimit+1))
	if err != nil {
		return nil, err
	}
	if sum := file.Get("sha256").String(); sum != "" && sum != fmt.Sprintf("%x", sha256.Sum256(data)) {
		return nil, errors.New("Dubias tokenizer checksum mismatch")
	}
	if !validDubiasTokenizer(data) {
		return nil, errors.New("invalid Dubias tokenizer bank")
	}
	return data, nil
}

func validDubiasTokenizer(data []byte) bool {
	return len(data) <= dubiasTokenizerLimit && json.Valid(data) && gjson.GetBytes(data, "classes").IsArray() && gjson.GetBytes(data, "probes").IsArray()
}

func (s *DubiasService) GetTokenizerBank(ctx context.Context) (json.RawMessage, error) {
	s.tokenizerMu.Lock()
	defer s.tokenizerMu.Unlock()
	if time.Since(s.tokenizerAt) < dubiasTTL {
		return s.tokenizer, nil
	}
	path, err := dubiasCachePath("tokenizer_bank.json")
	if err != nil {
		return nil, err
	}
	if info, err := os.Stat(path); err == nil && info.Size() <= dubiasTokenizerLimit && s.tokenizer == nil {
		if data, err := os.ReadFile(path); err == nil && validDubiasTokenizer(data) {
			s.tokenizer, s.tokenizerAt = data, info.ModTime()
			if time.Since(s.tokenizerAt) < dubiasTTL {
				return data, nil
			}
		}
	}
	data, err := downloadDubiasTokenizer(ctx)
	if err != nil {
		if s.tokenizer != nil && ctx.Err() == nil {
			slog.Debug("Dubias tokenizer refresh failed", "error", err)
			return s.tokenizer, nil
		}
		return nil, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "tokenizer-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return nil, err
	}
	s.tokenizer, s.tokenizerAt = data, time.Now()
	return data, nil
}

func normalizeDubiasModelSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = s[strings.LastIndexByte(s, '/')+1:]
	return strings.NewReplacer("_", "-", " ", "-").Replace(s)
}

func matchesDubiasBankEntry(reqSlug, modelID, displayName string) bool {
	if reqSlug == "" {
		return false
	}
	id := normalizeDubiasModelSlug(modelID)
	if id != "" && (reqSlug == id || strings.HasPrefix(reqSlug, id+"-") || strings.HasPrefix(id, reqSlug+"-")) {
		return true
	}
	rawDisplay := strings.ToLower(strings.TrimSpace(displayName))
	if rawDisplay == "" {
		return false
	}
	if reqSlug == strings.NewReplacer("_", "-", " ", "-").Replace(rawDisplay) {
		return true
	}
	var familyPrefix string
	for _, prefix := range []string{"gpt-", "claude-", "gemini-", "kimi-", "deepseek-", "grok-", "qwen-", "glm-"} {
		if strings.HasPrefix(rawDisplay, prefix) {
			familyPrefix = prefix
			break
		}
	}
	for _, seg := range strings.Split(rawDisplay, "/") {
		p := normalizeDubiasModelSlug(seg)
		if p == "" {
			continue
		}
		if reqSlug == p || (familyPrefix != "" && !strings.HasPrefix(p, familyPrefix) && reqSlug == familyPrefix+p) {
			return true
		}
	}
	return false
}

func isDubiasModelInBank(requested string, bankModels []DubiasBankModelItem) bool {
	req := normalizeDubiasModelSlug(requested)
	if req == "" {
		return false
	}
	for _, m := range bankModels {
		if matchesDubiasBankEntry(req, m.ID, m.DisplayName) {
			return true
		}
	}
	return false
}

func isDubiasModelMatch(requested string, candidate lmfpd.AnalysisResult, bankModels []DubiasBankModelItem) bool {
	req := normalizeDubiasModelSlug(requested)
	if req == "" {
		return false
	}
	display := candidate.DisplayName
	if display == "" {
		for _, m := range bankModels {
			if m.ID == candidate.Model {
				display = m.DisplayName
				break
			}
		}
	}
	return matchesDubiasBankEntry(req, candidate.Model, display)
}

func (s *DubiasService) AnalyzeOutputs(ctx context.Context, model string, outputs []lmfpd.Output, strict bool) (*DubiasAnalysis, error) {
	d, bank, err := s.loadDetector(ctx, false)
	if err != nil {
		return nil, err
	}
	a, err := d.Analyze(outputs, strict)
	if err != nil {
		return nil, infraerrors.BadRequest("DUBIAS_INVALID_OUTPUTS", err.Error())
	}
	outcome := DubiasOutcomeMismatch
	switch {
	case a.Decision == DubiasOutcomeNotModel:
		outcome = DubiasOutcomeNotModel
	case a.Decision == DubiasOutcomeUnscorable || len(a.Results) == 0:
		outcome = DubiasOutcomeUnscorable
	case isDubiasModelMatch(model, a.Results[0], bank.Models):
		outcome = DubiasOutcomeMatch
	case strings.TrimSpace(model) != "" && !isDubiasModelInBank(model, bank.Models):
		outcome = DubiasOutcomeUnlisted
	case a.Results[0].Probability == nil || *a.Results[0].Probability < 0.75:
		outcome = DubiasOutcomeLow
	}
	return &DubiasAnalysis{Analysis: a, Outcome: outcome, DetectorVersion: d.BuiltAt()}, nil
}

func ExtractPublicHTTPSHost(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme != "https" || u.User != nil {
		return ""
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "" || host == "localhost" || net.ParseIP(host) != nil || strings.Contains(host, ":") {
		return ""
	}
	for _, suffix := range []string{".local", ".localhost", ".localdomain", ".corp", ".intranet", ".home", ".arpa", ".test", ".invalid", ".onion"} {
		if strings.HasSuffix(host, suffix) {
			return ""
		}
	}
	return host
}

func ComputeDubiasAPIHostHash(rawURL string) string {
	host := ExtractPublicHTTPSHost(rawURL)
	if host == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("dubias:api-host:v1:" + host))
	return hex.EncodeToString(sum[:])
}

var dubiasDataClient = func() *http.Client {
	client := newSSRFSafeHTTPClient(130 * time.Second)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return client
}()

// Inference streams have a longer header deadline; the caller's context owns
// the total timeout. As with monitor probes, recheck public IPs at dial time.
var dubiasClient = &http.Client{
	Transport: &http.Transport{
		DialContext:           safeDialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          16,
		IdleConnTimeout:       monitorIdleConnTimeout,
		TLSHandshakeTimeout:   monitorTLSHandshakeTimeout,
		ResponseHeaderTimeout: 90 * time.Second,
	},
	CheckRedirect: dubiasDataClient.CheckRedirect,
}

func validateEndpointURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Fragment != "" || u.Hostname() == "" {
		return ErrChannelMonitorInvalidEndpoint
	}
	// validateEndpoint accepts a base URL only. Keep query parameters on the actual request.
	u.RawQuery = ""
	return validateEndpoint(u.String())
}

type dubiasTarget struct {
	base    string
	key     string
	account *Account
	proxy   string
	profile *tlsfingerprint.Profile
	headers http.Header
}

func (s *DubiasService) accountTarget(ctx context.Context, id int64) (*dubiasTarget, error) {
	a, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a.ParentAccountID != nil {
		a, err = s.accountRepo.GetByID(ctx, *a.ParentAccountID)
		if err != nil {
			return nil, err
		}
	}
	t := &dubiasTarget{account: a, headers: make(http.Header), base: normalizeEndpoint(a.GetCredential("base_url"))}
	if a.Proxy != nil {
		t.proxy = a.Proxy.URL()
	} else if a.ProxyID != nil && s.proxyRepo != nil {
		p, err := s.proxyRepo.GetByID(ctx, *a.ProxyID)
		if err != nil {
			return nil, err
		}
		t.proxy = p.URL()
	}
	if s.tlsFPService != nil {
		t.profile = s.tlsFPService.ResolveTLSProfile(a)
		if t.profile == nil {
			t.profile = resolveOpenAIAccountTLSProfile(a, s.tlsFPService)
		}
	}
	if !a.IsOAuth() {
		t.key = strings.TrimSpace(a.GetCredential("api_key"))
		if t.base == "" {
			switch a.Platform {
			case PlatformAnthropic:
				t.base = "https://api.anthropic.com"
			case PlatformOpenAI:
				t.base = "https://api.openai.com"
			case PlatformGemini:
				t.base = "https://generativelanguage.googleapis.com"
			case PlatformGrok:
				t.base = "https://api.x.ai"
			default:
				t.base = normalizeEndpoint(a.GetBaseURL())
			}
		}
	} else {
		var token func(context.Context, *Account) (string, error)
		switch a.Platform {
		case PlatformAnthropic:
			t.base = "https://api.anthropic.com"
			token = s.claudeTokenProvider.GetAccessToken
			t.headers.Set("Anthropic-Version", "2023-06-01")
		case PlatformOpenAI:
			if t.base == "" {
				t.base = "https://chatgpt.com/backend-api/codex"
			}
			token = s.openAITokenProvider.GetAccessToken
			ensureCodexIdentityHeaders(t.headers)
			if customUA := strings.TrimSpace(a.GetOpenAIUserAgent()); customUA != "" {
				t.headers.Set("User-Agent", customUA)
			}
			setOpenAIChatGPTAccountHeaders(t.headers, a)
			enforceCodexIdentityHeadersWithAccount(t.headers, a)
		case PlatformGemini:
			t.base = "https://generativelanguage.googleapis.com"
			token = s.geminiTokenProvider.GetAccessToken
		case PlatformGrok:
			t.base = "https://api.x.ai/v1"
			token = s.grokTokenProvider.GetAccessToken
		default:
			return nil, infraerrors.BadRequest("DUBIAS_UNSUPPORTED_ACCOUNT", "unsupported OAuth platform")
		}
		// The OAuth providers reject setup-token accounts; use the gateway's stored-token path.
		if a.Type == AccountTypeSetupToken {
			t.key = strings.TrimSpace(a.GetCredential("access_token"))
		} else {
			t.key, err = token(ctx, a)
			if err != nil {
				return nil, err
			}
		}
	}
	if a.Platform == PlatformAnthropic && (a.IsOAuth() || !isOfficialAnthropicAPIBaseURL(t.base)) {
		for k, v := range claude.DefaultHeaders() {
			t.headers.Set(k, v)
		}
	}
	return t, nil
}

func (s *DubiasService) monitorTarget(ctx context.Context, m *ChannelMonitor) (*dubiasTarget, error) {
	if m.AccountID != nil && (strings.TrimSpace(m.Endpoint) == "" || strings.TrimSpace(m.APIKey) == "") {
		return s.accountTarget(ctx, *m.AccountID)
	}
	if m.APIKeyDecryptFailed {
		return nil, ErrChannelMonitorAPIKeyDecryptFailed
	}
	if strings.TrimSpace(m.Endpoint) == "" {
		return nil, ErrChannelMonitorInvalidEndpoint
	}
	t := &dubiasTarget{base: normalizeEndpoint(m.Endpoint), key: strings.TrimSpace(m.APIKey), headers: make(http.Header)}
	for k, v := range m.ExtraHeaders {
		if !IsForbiddenHeaderName(k) {
			t.headers.Set(k, v)
		}
	}
	return t, nil
}

var dubiasGeminiModel = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

// Never resolve a client-supplied URL against a managed credential. Only the
// Gemini operation and model-list pagination can come from the requested URL.
func (t *dubiasTarget) endpoint(req DubiasProxyRequest) (string, bool, error) {
	stream, ok := req.Body["stream"].(bool)
	if !ok && req.Body["stream"] != nil {
		return "", false, infraerrors.BadRequest("DUBIAS_STREAM", "stream must be boolean")
	}
	if t.base == "" {
		return "", false, ErrChannelMonitorInvalidEndpoint
	}
	if t.account == nil && req.MonitorID == nil {
		return t.base, stream || strings.Contains(t.base, ":streamGenerateContent"), nil
	}
	u, err := url.Parse(t.base)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", false, ErrChannelMonitorInvalidEndpoint
	}
	for _, suffix := range []string{"/chat/completions", "/responses", "/messages", "/models"} {
		u.Path = strings.TrimSuffix(u.Path, suffix)
	}
	base := u.String()
	if req.Method == http.MethodGet {
		switch {
		case t.account != nil && t.account.IsOAuth() && t.account.Platform == PlatformOpenAI:
			base += "/models"
		case req.Format == "gemini":
			base = joinURL(strings.TrimSuffix(base, "/v1"), "/v1beta/models")
		default:
			base = joinURL(base, "/v1/models")
		}
		if requested, err := url.Parse(req.URL); err == nil {
			params, pagination := requested.Query(), make(url.Values)
			for _, name := range []string{"after_id", "starting_after", "page_token", "pageToken", "cursor"} {
				if value := params.Get(name); value != "" {
					pagination.Set(name, value)
				}
			}
			if len(pagination) > 0 {
				base += "?" + pagination.Encode()
			}
		}
		return base, false, nil
	}
	if t.account != nil && t.account.IsOAuth() {
		switch t.account.Platform {
		case PlatformAnthropic:
			if req.Format != "anthropic" {
				return "", false, infraerrors.BadRequest("DUBIAS_FORMAT", "Anthropic OAuth accounts require anthropic format")
			}
			return base + "/v1/messages?beta=true", stream, nil
		case PlatformOpenAI:
			if req.Format != "responses" {
				return "", false, infraerrors.BadRequest("DUBIAS_FORMAT", "OpenAI OAuth accounts require responses format")
			}
			if req.Body != nil {
				if rawInput, hasInput := req.Body["input"]; hasInput && rawInput != nil {
					_, isAnySlice := rawInput.([]any)
					_, isStr := rawInput.(string)
					if !isAnySlice && !isStr {
						if encoded, marshalErr := json.Marshal(req.Body); marshalErr == nil {
							_ = json.Unmarshal(encoded, &req.Body)
						}
					}
				}
				if modelStr, ok := req.Body["model"].(string); ok && strings.TrimSpace(modelStr) != "" {
					req.Body["model"] = normalizeOpenAIModelForUpstream(t.account, modelStr)
				}
				codexRes := applyCodexOAuthTransformWithOptions(req.Body, codexOAuthTransformOptions{
					SkipDefaultInstructions: true,
					PreserveToolCallIDs:     true,
				})
				if codexRes.Error != nil {
					return "", false, infraerrors.BadRequest("DUBIAS_CODEX_TRANSFORM", codexRes.Error.Error())
				}
				ensureCodexOAuthInstructionsField(req.Body)
			}
			return base + "/responses", true, nil
		}
	}
	if req.Format == "gemini" {
		base = joinURL(strings.TrimSuffix(base, "/v1"), "/v1beta/models")
		model, ok := req.Body["model"].(string)
		if !ok && req.Body["model"] != nil {
			return "", false, infraerrors.BadRequest("DUBIAS_MODEL", "model must be a string")
		}
		if u, err := url.Parse(req.URL); err == nil {
			if model == "" {
				_, tail, _ := strings.Cut(u.Path, "models/")
				model, _, _ = strings.Cut(tail, ":")
			}
			stream = stream || strings.HasSuffix(u.Path, ":streamGenerateContent") || u.Query().Get("alt") == "sse"
		}
		model = strings.TrimPrefix(model, "models/")
		if !dubiasGeminiModel.MatchString(model) {
			return "", false, infraerrors.BadRequest("DUBIAS_MODEL", "invalid Gemini model")
		}
		delete(req.Body, "model")
		delete(req.Body, "stream")
		if stream {
			return base + "/" + model + ":streamGenerateContent?alt=sse", true, nil
		}
		return base + "/" + model + ":generateContent", false, nil
	}
	switch req.Format {
	case "responses":
		return joinURL(base, "/v1/responses"), stream, nil
	case "anthropic":
		return joinURL(base, "/v1/messages"), stream, nil
	default:
		return joinURL(base, "/v1/chat/completions"), stream, nil
	}
}

func (s *DubiasService) Proxy(ctx context.Context, req DubiasProxyRequest, key string) (*http.Response, string, error) {
	var t *dubiasTarget
	var err error
	switch {
	case req.MonitorID != nil:
		m, getErr := s.monitorService.Get(ctx, *req.MonitorID)
		if getErr != nil {
			return nil, "", getErr
		}
		t, err = s.monitorTarget(ctx, m)
	case req.AccountID != nil:
		t, err = s.accountTarget(ctx, *req.AccountID)
	default:
		t = &dubiasTarget{base: strings.TrimSpace(req.URL), key: key}
	}
	if err != nil {
		return nil, "", err
	}
	return s.sendDubias(ctx, t, req)
}

func (s *DubiasService) sendDubias(ctx context.Context, t *dubiasTarget, req DubiasProxyRequest) (*http.Response, string, error) {
	if t.key == "" {
		return nil, "", ErrChannelMonitorMissingAPIKey
	}
	if err := validateExtraHeaders(req.ExtraHeaders); err != nil {
		return nil, "", err
	}
	if req.Method == "" {
		req.Method = http.MethodPost
	}
	target, stream, err := t.endpoint(req)
	if err != nil {
		return nil, "", err
	}
	if err := validateEndpointURL(target); err != nil {
		return nil, "", err
	}
	var body io.Reader
	if req.Method == http.MethodPost {
		data, err := json.Marshal(req.Body)
		if err != nil {
			return nil, "", err
		}
		body = bytes.NewReader(data)
	}
	ctx = WithHTTPUpstreamRedirectsDisabled(WithHTTPUpstreamPublicHostsOnly(ctx))
	r, err := http.NewRequestWithContext(ctx, req.Method, target, body)
	if err != nil {
		return nil, "", ErrChannelMonitorInvalidEndpoint
	}
	if t.account != nil && t.account.IsOAuth() && t.account.Platform == PlatformOpenAI && r.URL != nil && strings.EqualFold(r.URL.Hostname(), "chatgpt.com") {
		r.Host = "chatgpt.com"
	}
	h := r.Header
	h.Set("Content-Type", "application/json")
	h.Set("Accept", "application/json")
	if stream {
		h.Set("Accept", "text/event-stream")
	}
	for k, v := range req.ExtraHeaders {
		if !isHeaderOverrideBlockedName(strings.ToLower(k)) {
			h.Set(k, v)
		}
	}
	switch {
	case t.account != nil && t.account.IsOAuth():
		h.Set("Authorization", "Bearer "+t.key)
	case req.Format == "anthropic":
		h.Set("X-Api-Key", t.key)
		h.Set("Anthropic-Version", "2023-06-01")
	case req.Format == "gemini":
		h.Set("X-Goog-Api-Key", t.key)
	default:
		h.Set("Authorization", "Bearer "+t.key)
	}
	if req.Format == "anthropic" && req.Body["speed"] != nil {
		h.Set("Anthropic-Beta", "fast-mode-2026-02-01")
	}
	for k, v := range t.headers {
		h.Set(k, v[0])
	}
	if t.account != nil {
		t.account.ApplyHeaderOverrides(ctx, h)
	}
	var resp *http.Response
	if a := t.account; a != nil && s.httpUpstream != nil {
		resp, err = s.httpUpstream.DoWithTLS(r, t.proxy, a.ID, a.Concurrency, t.profile)
	} else {
		resp, err = dubiasClient.Do(r) //nolint:gosec // validateEndpointURL + safeDialContext, no redirects.
	}
	if err != nil {
		return nil, "", infraerrors.New(http.StatusBadGateway, "DUBIAS_UPSTREAM", "Dubias upstream request failed")
	}
	normalizeDubiasResponseContentType(resp, stream)
	return resp, ComputeDubiasAPIHostHash(target), nil
}

type dubiasReplayBody struct {
	io.Reader
	io.Closer
}

func normalizeDubiasResponseContentType(resp *http.Response, expectStream bool) {
	if resp == nil || resp.Body == nil || resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return
	}
	ct := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Type")))
	if strings.Contains(ct, "text/event-stream") || (!expectStream && strings.Contains(ct, "application/json")) {
		return
	}
	origBody := resp.Body
	br := bufio.NewReaderSize(origBody, 4096)
	resp.Body = &dubiasReplayBody{Reader: br, Closer: origBody}
	_, _ = br.Peek(1)
	if n := br.Buffered(); n > 0 && n < 16 {
		if first, _ := br.Peek(n); bytes.IndexByte(first, '\n') < 0 {
			_, _ = br.Peek(16)
		}
	}
	k := min(br.Buffered(), 128)
	if k == 0 {
		return
	}
	sniff, _ := br.Peek(k)
	trimmed := bytes.TrimLeft(sniff, " \t\r\n\xef\xbb\xbf")
	switch {
	case bytes.HasPrefix(trimmed, []byte("event:")),
		bytes.HasPrefix(trimmed, []byte("data:")),
		bytes.HasPrefix(trimmed, []byte("id:")),
		bytes.HasPrefix(trimmed, []byte("retry:")),
		(expectStream && bytes.HasPrefix(trimmed, []byte(":"))):
		if resp.Header == nil {
			resp.Header = make(http.Header)
		}
		resp.Header.Set("Content-Type", "text/event-stream; charset=utf-8")
	case !strings.Contains(ct, "application/json") &&
		(bytes.HasPrefix(trimmed, []byte("{")) || bytes.HasPrefix(trimmed, []byte("["))):
		if resp.Header == nil {
			resp.Header = make(http.Header)
		}
		resp.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
}

func (s *DubiasService) GetRecord(ctx context.Context, kind string, id int64) (*DubiasFingerprintState, error) {
	return s.repo.GetByTarget(ctx, kind, id)
}

func (s *DubiasService) BatchSummaries(ctx context.Context, kind string, ids []int64) (map[int64]*DubiasFingerprintSummary, error) {
	states, err := s.repo.BatchGetByTargets(ctx, kind, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]*DubiasFingerprintSummary, len(states))
	for id, state := range states {
		out[id] = state.Summary()
	}
	return out, nil
}

func (s *DubiasService) SaveAccountConfig(ctx context.Context, id int64, in DubiasAccountConfigInput) (*DubiasFingerprintState, error) {
	acc, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.IntervalSeconds == 0 {
		in.IntervalSeconds = 43200
	}
	existing, _ := s.repo.GetByTarget(ctx, DubiasTargetAccount, id)
	opts := DefaultDubiasOptions()
	if existing != nil && existing.Options.Format != "" {
		opts = existing.Options
	}
	if in.Options != nil {
		prevFormat := opts.Format
		opts = *in.Options
		if opts.Format == "" {
			opts.Format = prevFormat
		}
	}
	opts.Format = effectiveDubiasAccountFormat(&dubiasTarget{account: acc}, opts.Format)
	modelName := strings.TrimSpace(in.Model)
	if modelName == "" && in.Options != nil {
		modelName = strings.TrimSpace(in.Options.Model)
	}
	opts.Model = modelName
	return s.repo.UpsertConfig(ctx, DubiasTargetAccount, id, in.Enabled, in.IntervalSeconds, opts)
}

func (s *DubiasService) BatchSaveAccountConfig(ctx context.Context, in DubiasBatchAccountConfigInput) (map[int64]*DubiasFingerprintSummary, error) {
	seen := make(map[int64]struct{}, len(in.AccountIDs))
	out := make(map[int64]*DubiasFingerprintSummary, len(in.AccountIDs))
	single := DubiasAccountConfigInput{
		Enabled:         in.Enabled,
		IntervalSeconds: in.IntervalSeconds,
		Model:           in.Model,
		Options:         in.Options,
	}
	for _, id := range in.AccountIDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		state, err := s.SaveAccountConfig(ctx, id, single)
		if err != nil {
			return nil, err
		}
		out[id] = state.Summary()
	}
	return out, nil
}

func (s *DubiasService) DeleteAccount(ctx context.Context, id int64) error {
	return s.repo.DeleteByTarget(ctx, DubiasTargetAccount, id)
}

func (s *DubiasService) ListAlerts(ctx context.Context) ([]DubiasAlert, error) {
	states, err := s.repo.ListActiveAlerts(ctx, DubiasTargetAccount)
	if err != nil {
		return nil, err
	}
	if len(states) == 0 {
		return []DubiasAlert{}, nil
	}
	ids := make([]int64, len(states))
	for i, state := range states {
		ids[i] = state.TargetID
	}
	accounts, err := s.accountRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]*Account, len(accounts))
	for _, acc := range accounts {
		if acc != nil {
			byID[acc.ID] = acc
		}
	}
	alerts := make([]DubiasAlert, 0, len(states))
	for _, state := range states {
		acc := byID[state.TargetID]
		if acc == nil {
			continue
		}
		alerts = append(alerts, DubiasAlert{
			DubiasFingerprintSummary: state.Summary(),
			AccountID:                acc.ID,
			AccountName:              acc.Name,
			Platform:                 acc.Platform,
			AccountType:              acc.Type,
		})
	}
	return alerts, nil
}

func (s *DubiasService) AcknowledgeAlert(ctx context.Context, accountID int64) error {
	return s.repo.AcknowledgeAlert(ctx, DubiasTargetAccount, accountID)
}

func (s *DubiasService) SaveRecord(ctx context.Context, in DubiasRecordInput) (*DubiasFingerprintState, error) {
	switch in.TargetType {
	case "":
		if in.TargetID != 0 {
			return nil, infraerrors.BadRequest("DUBIAS_TARGET", "missing fingerprint target type")
		}
	case DubiasTargetAccount:
		if _, err := s.accountRepo.GetByID(ctx, in.TargetID); err != nil {
			return nil, err
		}
	case DubiasTargetChannelMonitor:
		if _, err := s.monitorService.Get(ctx, in.TargetID); err != nil {
			return nil, err
		}
	default:
		return nil, infraerrors.BadRequest("DUBIAS_TARGET", "invalid fingerprint target")
	}
	if in.TokenizerReport != nil {
		in.TokenizerVerdict = in.TokenizerReport.Verdict
	}
	state := &DubiasFingerprintState{DubiasFingerprintSummary: DubiasFingerprintSummary{
		TargetType: in.TargetType, TargetID: in.TargetID, TestedModel: in.TestedModel, TopModel: in.TopModel, TopDisplayName: in.TopDisplayName,
		Outcome: in.Outcome, Probability: in.Probability, RankingScore: in.RankingScore, UsedOutputs: in.UsedOutputs,
		DetectorVersion: in.DetectorVersion, ErrorMessage: in.ErrorMessage}, ResultJSON: in.ResultJSON, TokenizerVerdict: in.TokenizerVerdict}
	if in.Options != nil {
		state.Options = *in.Options
	}
	if in.Analysis != nil {
		if err := state.setAnalysis(in.Analysis); err != nil {
			return nil, err
		}
		if state.DetectorVersion == "" {
			state.DetectorVersion = in.Analysis.ModelVersion.BaseSHA256
		}
	}
	share := in.ShareStats && (in.Options == nil || in.Options.ShareStats)
	if in.TargetType == "" {
		// 自定义接口没有可持久化的目标，且不应生成虚构的账号或监控记录。
		if share {
			s.ReportTelemetry(ctx, state, in.APIHostHash)
		}
		return nil, nil
	}
	return s.persistDubias(ctx, state, share, in.APIHostHash)
}

func (s *DubiasFingerprintState) setAnalysis(a *lmfpd.Analysis) error {
	if a.UsedOutputs < 0 || a.UsedOutputs > 3 {
		return infraerrors.BadRequest("DUBIAS_OUTPUT_COUNT", "invalid used_outputs")
	}
	s.UsedOutputs, s.Probability, s.RankingScore = a.UsedOutputs, a.Probability, a.RankingScore
	s.TopModel, s.TopDisplayName = a.Prediction, a.PredictionName
	if len(a.Results) > 0 {
		s.TopModel, s.TopDisplayName = a.Results[0].Model, a.Results[0].DisplayName
	}
	result, err := json.Marshal(a)
	if err != nil {
		return err
	}
	s.ResultJSON = result
	return nil
}

func (s *DubiasService) persistDubias(ctx context.Context, state *DubiasFingerprintState, share bool, hostHash string) (*DubiasFingerprintState, error) {
	saved, err := s.repo.UpsertCheckResult(ctx, state)
	if err != nil {
		return nil, err
	}
	if share && (saved.TargetType == DubiasTargetAccount || saved.Options.ShareStats) && hostHash != "" && saved.Outcome != DubiasOutcomeError {
		s.ReportTelemetry(ctx, saved, hostHash)
	}
	return saved, nil
}

var (
	dubiasHostHash     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	dubiasModelID      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*(/[A-Za-z0-9][A-Za-z0-9_.-]*)?$`)
	dubiasSecretPrefix = regexp.MustCompile(`(?i)(^|/)(sk[-_]|AIza|Bearer|eyJ|gh[pousr]_|adm_|api[-_]?key)`)
	dubiasVersion      = regexp.MustCompile(`^([0-9a-f]{7,64}|v?[0-9][0-9TtZz:.+ -]*)$`)
)

// Only these scalar fields can reach the analytics endpoint. Do not serialize
// the record, analysis, original request, arbitrary properties or error text.
func (s *DubiasService) ReportTelemetry(ctx context.Context, state *DubiasFingerprintState, hostHash string) {
	if !dubiasHostHash.MatchString(hostHash) || !dubiasVersion.MatchString(state.DetectorVersion) {
		return
	}
	for _, name := range []string{state.TestedModel, state.TopModel} {
		if name != "" && (!dubiasModelID.MatchString(name) || dubiasSecretPrefix.MatchString(name)) {
			return
		}
	}
	switch state.Outcome {
	case DubiasOutcomeMatch, DubiasOutcomeMismatch, DubiasOutcomeLow, DubiasOutcomeUnscorable, DubiasOutcomeNotModel:
	default:
		return
	}
	key := hostHash + ":" + state.TestedModel + ":" + state.Outcome
	if len(key) > 255 {
		key = fmt.Sprintf("%x", sha256.Sum256([]byte(key)))
	}
	if state.LastTelemetryKey == key && state.LastTelemetryAt != nil && time.Since(*state.LastTelemetryAt) < 24*time.Hour {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	props := map[string]any{"model": state.TestedModel, "top": state.TopModel, "outcome": state.Outcome, "used_outputs": state.UsedOutputs, "detector_version": state.DetectorVersion, "api_host_hash": hostHash}
	if err := sendDubiasEvent(ctx, "detect", props); err != nil {
		slog.Debug("Dubias telemetry failed", "error", err)
		return
	}
	if state.Outcome == DubiasOutcomeMatch {
		delete(props, "top")
		delete(props, "outcome")
		if err := sendDubiasEvent(ctx, "detect-genuine", props); err != nil {
			slog.Debug("Dubias genuine telemetry failed", "error", err)
		}
	}
	if state.TargetID == 0 {
		return
	}
	now := time.Now()
	if err := s.repo.MarkTelemetrySent(ctx, state.TargetType, state.TargetID, key, now); err != nil {
		slog.Debug("Dubias telemetry checkpoint failed", "error", err)
		return
	}
	state.LastTelemetryAt, state.LastTelemetryKey = &now, key
}

func sendDubiasEvent(ctx context.Context, event string, props map[string]any) error {
	properties, err := json.Marshal(props)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(map[string]string{"site_id": "6cf9c2f050cc", "hostname": "lm.ikale.io", "pathname": "/", "querystring": "?mode=api", "language": "zh-CN", "page_title": "Dubias", "type": "custom_event", "event_name": event, "properties": string(properties)})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://a.ika.zip/api/track", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := dubiasDataClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("telemetry HTTP %d", resp.StatusCode)
	}
	return nil
}

func dubiasReplyText(data gjson.Result, format string, hasText bool) string {
	var b strings.Builder
	switch format {
	case "openai":
		if delta := data.Get("choices.0.delta.content"); delta.Exists() {
			return delta.String()
		}
		return data.Get("choices.0.message.content").String()
	case "responses":
		switch data.Get("type").String() {
		case "response.output_text.delta":
			return data.Get("delta").String()
		case "response.output_text.done":
			if !hasText {
				return data.Get("text").String()
			}
		case "response.completed":
			if hasText {
				return ""
			}
			data = data.Get("response")
		}
		for _, item := range data.Get("output").Array() {
			for _, part := range item.Get("content").Array() {
				if part.Get("type").String() == "output_text" {
					b.WriteString(part.Get("text").String())
				}
			}
		}
	case "anthropic":
		switch data.Get("type").String() {
		case "content_block_delta":
			return data.Get("delta.text").String()
		case "content_block_start":
			return data.Get("content_block.text").String()
		}
		for _, part := range data.Get("content").Array() {
			if part.Get("type").String() == "text" {
				b.WriteString(part.Get("text").String())
			}
		}
	case "gemini":
		for _, part := range data.Get("candidates.0.content.parts").Array() {
			if !part.Get("thought").Bool() {
				b.WriteString(part.Get("text").String())
			}
		}
	}
	return b.String()
}

func formatDubiasUpstreamErrorMessage(prefix, detail string) string {
	detail = strings.Join(strings.Fields(strings.TrimSpace(detail)), " ")
	if len(detail) > 240 {
		detail = detail[:240] + "..."
	}
	if detail == "" {
		return prefix
	}
	return prefix + ": " + detail
}

func readDubiasReply(resp *http.Response, format string, expected int, relaxed bool, cancel context.CancelFunc) (string, error) {
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
		detail := strings.TrimSpace(gjson.GetBytes(raw, "error.message").String())
		if detail == "" {
			detail = strings.TrimSpace(gjson.GetBytes(raw, "message").String())
		}
		if detail == "" {
			detail = strings.TrimSpace(gjson.GetBytes(raw, "detail").String())
		}
		msg := formatDubiasUpstreamErrorMessage(fmt.Sprintf("HTTP %d", resp.StatusCode), detail)
		return "", infraerrors.New(http.StatusBadGateway, "DUBIAS_UPSTREAM_HTTP", msg)
	}
	const maxReply = 4 << 20
	reader := &io.LimitedReader{R: resp.Body, N: maxReply + 1}
	if !strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream") {
		raw, err := io.ReadAll(reader)
		if err != nil {
			return "", err
		}
		if reader.N == 0 || !json.Valid(raw) {
			return "", infraerrors.New(http.StatusBadGateway, "DUBIAS_INVALID_REPLY", "invalid Dubias reply")
		}
		return dubiasReplyText(gjson.ParseBytes(raw), format, false), nil
	}
	var text strings.Builder
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), maxReply)
	for scanner.Scan() {
		payload, ok := strings.CutPrefix(scanner.Text(), "data:")
		if !ok {
			continue
		}
		payload = strings.TrimSpace(payload)
		if payload == "[DONE]" {
			break
		}
		if payload == "" {
			continue
		}
		if !gjson.Valid(payload) {
			return "", infraerrors.New(http.StatusBadGateway, "DUBIAS_INVALID_STREAM", "invalid Dubias stream event")
		}
		data := gjson.Parse(payload)
		if hasDubiasStreamError(data) {
			detail := strings.TrimSpace(data.Get("error.message").String())
			if detail == "" {
				detail = strings.TrimSpace(data.Get("response.error.message").String())
			}
			msg := formatDubiasUpstreamErrorMessage("upstream stream failed", detail)
			return "", infraerrors.New(http.StatusBadGateway, "DUBIAS_UPSTREAM_STREAM", msg)
		}
		delta := dubiasReplyText(data, format, text.Len() > 0)
		if delta != "" {
			text.WriteString(delta)
			// As in the SDK, a trailing digit may still belong to an incomplete token.
			if relaxed && len(lmfpd.ParseNumbers(strings.TrimRight(text.String(), "0123456789"))) >= expected {
				cancel()
				return text.String(), nil
			}
		}
		switch data.Get("type").String() {
		case "response.completed", "message_stop":
			return text.String(), nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	if reader.N == 0 {
		return "", infraerrors.New(http.StatusBadGateway, "DUBIAS_STREAM_TOO_LARGE", "Dubias stream too large")
	}
	return text.String(), nil
}

func hasDubiasStreamError(data gjson.Result) bool {
	switch data.Get("type").String() {
	case "error", "response.failed":
		return true
	}
	errVal := data.Get("error")
	return errVal.Exists() && errVal.Type != gjson.Null && errVal.Type != gjson.False && strings.TrimSpace(errVal.Raw) != `""`
}

var dubiasAPIs = map[string]lmfpd.API{"openai": lmfpd.APIChatCompletions, "responses": lmfpd.APIResponses, "anthropic": lmfpd.APIMessages, "gemini": lmfpd.APIGemini}

func effectiveDubiasAccountFormat(t *dubiasTarget, configured string) string {
	if t != nil && t.account != nil {
		a := t.account
		if a.IsOAuth() {
			switch a.Platform {
			case PlatformOpenAI:
				return "responses"
			case PlatformAnthropic:
				return "anthropic"
			case PlatformGemini:
				return "gemini"
			case PlatformGrok:
				return "openai"
			}
		} else {
			switch a.Platform {
			case PlatformAnthropic:
				return "anthropic"
			case PlatformGemini:
				return "gemini"
			case PlatformOpenAI:
				if configured == "responses" {
					return "responses"
				}
			default:
				switch a.GetAPIProtocol() {
				case APIProtocolAnthropic:
					return "anthropic"
				case APIProtocolResponses:
					return "responses"
				}
				switch a.Platform {
				case PlatformGrok, PlatformDeepseek, PlatformKimi, PlatformZhipu, PlatformMiniMax:
					if configured == "" || configured == "responses" {
						return "openai"
					}
				}
			}
		}
	}
	if _, ok := dubiasAPIs[configured]; ok {
		return configured
	}
	return "responses"
}

func resolveDubiasAccountModel(account *Account, state *DubiasFingerprintState, overrideModel string) string {
	if m := strings.TrimSpace(overrideModel); m != "" {
		return m
	}
	if state != nil {
		if m := strings.TrimSpace(state.Options.Model); m != "" {
			return m
		}
		if state.Outcome != DubiasOutcomeError {
			if m := strings.TrimSpace(state.TestedModel); m != "" {
				return m
			}
		}
	}
	if account == nil {
		return openai.DefaultTestModel
	}
	if mapping := account.GetModelMapping(); len(mapping) > 0 {
		keys := make([]string, 0, len(mapping))
		for k := range mapping {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			target := strings.TrimSpace(mapping[k])
			if target != "" && !strings.Contains(target, "*") {
				return target
			}
			key := strings.TrimSpace(k)
			if key != "" && !strings.Contains(key, "*") {
				return key
			}
		}
	}
	if m := strings.TrimSpace(account.providerDefaultTestModel()); m != "" {
		return m
	}
	switch account.Platform {
	case PlatformAnthropic, PlatformAntigravity:
		return claude.DefaultTestModel
	case PlatformOpenAI:
		return openai.DefaultTestModel
	case PlatformGemini:
		return geminiDefaultTestModel(account)
	case PlatformGrok:
		return "grok-3"
	case PlatformDeepseek:
		return "deepseek-chat"
	case PlatformKimi:
		return "kimi-k2-0711-preview"
	case PlatformZhipu:
		return "glm-4.5"
	case PlatformMiniMax:
		return "MiniMax-M1"
	default:
		return openai.DefaultTestModel
	}
}

func (s *DubiasService) sampleAccount(ctx context.Context, t *dubiasTarget, accountID int64, modelName string, opts DubiasOptions, ch lmfpd.Challenge) (string, string, error) {
	format := effectiveDubiasAccountFormat(t, opts.Format)
	built, err := lmfpd.BuildRequest(lmfpd.DetectConfig{
		BaseURL: "https://api.invalid", APIKey: "unused", Model: modelName,
		API: dubiasAPIs[format], Effort: opts.Effort, ServiceTier: opts.ServiceTier, NoStream: !opts.Stream,
	}, ch.Prompt)
	if err != nil {
		return "", "", err
	}
	req := DubiasProxyRequest{AccountID: &accountID, URL: built.URL, Format: format, Body: built.Body}
	ctx, cancel := context.WithTimeout(ctx, 180*time.Second)
	defer cancel()
	resp, hash, err := s.sendDubias(ctx, t, req)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = resp.Body.Close() }()
	text, err := readDubiasReply(resp, format, ch.ExpectedCount, opts.Relaxed, cancel)
	return text, hash, err
}

func (s *DubiasService) checkAccount(ctx context.Context, accountID int64, modelName string, opts DubiasOptions) (*DubiasAnalysis, string, error) {
	t, err := s.accountTarget(ctx, accountID)
	if err != nil {
		return nil, "", err
	}
	challenges, err := lmfpd.GenerateChallenges(3)
	if err != nil {
		return nil, "", err
	}
	outputs := make([]lmfpd.Output, len(challenges))
	hashes := make([]string, len(challenges))
	failures := make([]error, len(challenges))
	var wg sync.WaitGroup
	for i, ch := range challenges {
		run := func() {
			outputs[i].ExpectedCount = ch.ExpectedCount
			outputs[i].Text, hashes[i], failures[i] = s.sampleAccount(ctx, t, accountID, modelName, opts, ch)
		}
		if opts.Parallel {
			wg.Go(run)
		} else {
			run()
		}
	}
	wg.Wait()
	var hash string
	valid := 0
	for i, output := range outputs {
		if failures[i] == nil && output.Text != "" {
			hash = hashes[i]
			valid++
		}
	}
	if valid == 0 || (!opts.Relaxed && valid != len(challenges)) {
		if err := errors.Join(failures...); err != nil {
			return nil, "", err
		}
		return nil, "", infraerrors.New(http.StatusBadGateway, "DUBIAS_EMPTY_REPLY", "empty Dubias reply")
	}
	analysis, err := s.AnalyzeOutputs(ctx, modelName, outputs, !opts.Relaxed)
	return analysis, hash, err
}

func (s *DubiasService) RunAccountFingerprintCheck(ctx context.Context, accountID int64, overrideModel string, overrideFormat ...string) (*DubiasFingerprintState, error) {
	var fmtOverride string
	if len(overrideFormat) > 0 {
		fmtOverride = strings.TrimSpace(overrideFormat[0])
	}
	return s.runAccount(ctx, accountID, overrideModel, fmtOverride, false)
}

func (s *DubiasService) runAccount(ctx context.Context, accountID int64, overrideModel, overrideFormat string, scheduled bool) (*DubiasFingerprintState, error) {
	runKey := fmt.Sprintf("account:%d", accountID)
	if _, busy := s.running.LoadOrStore(runKey, struct{}{}); busy {
		return nil, infraerrors.Conflict("DUBIAS_RUNNING", "fingerprint check already running")
	}
	defer s.running.Delete(runKey)
	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	config, err := s.repo.GetByTarget(ctx, DubiasTargetAccount, accountID)
	if err != nil {
		return nil, err
	}
	if scheduled && (config == nil || !config.Enabled || acc.Status != StatusActive || (config.LastCheckedAt != nil && time.Since(*config.LastCheckedAt) < time.Duration(config.IntervalSeconds)*time.Second)) {
		return nil, nil
	}
	opts := DefaultDubiasOptions()
	if config != nil {
		defaultFmt := opts.Format
		opts = config.Options
		if !config.Enabled {
			opts.Format = defaultFmt
		}
	}
	if _, ok := dubiasAPIs[overrideFormat]; ok {
		opts.Format = overrideFormat
	}
	testedModel := resolveDubiasAccountModel(acc, config, overrideModel)
	result, hash, checkErr := s.checkAccount(ctx, accountID, testedModel, opts)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	state := &DubiasFingerprintState{
		DubiasFingerprintSummary: DubiasFingerprintSummary{
			TargetType:  DubiasTargetAccount,
			TargetID:    accountID,
			TestedModel: testedModel,
			Options:     opts,
		},
	}
	if checkErr != nil {
		state.Outcome = DubiasOutcomeError
		state.ErrorMessage = "fingerprint check failed"
		var appErr *infraerrors.ApplicationError
		switch {
		case errors.As(checkErr, &appErr):
			state.ErrorMessage = appErr.Message
		case errors.Is(checkErr, context.DeadlineExceeded):
			state.ErrorMessage = "fingerprint check timed out"
		}
		slog.Warn("Dubias account check failed", "account_id", accountID, "model", testedModel, "error", checkErr)
	} else {
		state.Outcome, state.DetectorVersion = result.Outcome, result.DetectorVersion
		if err := state.setAnalysis(result.Analysis); err != nil {
			return nil, err
		}
	}
	return s.persistDubias(ctx, state, opts.ShareStats, hash)
}

func (s *DubiasService) BatchRunAccountFingerprintChecks(ctx context.Context, in DubiasBatchRunAccountsInput) []DubiasBatchRunAccountItem {
	seen := make(map[int64]struct{}, len(in.AccountIDs))
	ids := make([]int64, 0, len(in.AccountIDs))
	for _, id := range in.AccountIDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	results := make([]DubiasBatchRunAccountItem, len(ids))
	sem := make(chan struct{}, 3)
	var wg sync.WaitGroup
	for idx, id := range ids {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			item := DubiasBatchRunAccountItem{AccountID: id}
			state, err := s.RunAccountFingerprintCheck(ctx, id, in.Model)
			if err != nil {
				item.Error = err.Error()
			} else if state != nil {
				item.Summary = state.Summary()
			}
			results[idx] = item
		})
	}
	wg.Wait()
	return results
}

func (s *DubiasService) Start() {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.wg.Go(func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				due, err := s.repo.ListDueAccounts(ctx, time.Now(), 5)
				if err != nil {
					slog.Warn("Dubias scheduling failed", "error", err)
					continue
				}
				for _, state := range due {
					if ctx.Err() != nil {
						return
					}
					if _, err := s.runAccount(ctx, state.TargetID, "", "", true); err != nil {
						slog.Warn("Dubias account check failed", "account_id", state.TargetID, "error", err)
					}
				}
			}
		}
	})
}

func (s *DubiasService) Stop() {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.cancel != nil {
		s.cancel()
		s.wg.Wait()
		s.cancel = nil
	}
}
