package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"math"
	"net/http"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/tidwall/gjson"
	"golang.org/x/sync/singleflight"
)

const (
	SettingKeyUpstreamHallSync  = "upstream_hall_sync_settings"
	UpstreamHallBindingExtraKey = "upstream_hall_binding"

	defaultUpstreamHallBaseURL         = "https://aihub.top"
	defaultUpstreamHallIntervalMinutes = 3
	minUpstreamHallIntervalMinutes     = 1
	maxUpstreamHallIntervalMinutes     = 24 * 60
	defaultUpstreamHallProfitMargin    = 0.03

	upstreamHallCatalogCacheTTL      = 30 * time.Second
	upstreamHallForceRefreshCooldown = 5 * time.Second
	upstreamHallRequestTimeout       = 35 * time.Second
	upstreamHallMaxBodyBytes         = 64 * 1024 * 1024
	upstreamHallMaxArtifactBytes     = 16 * 1024 * 1024
	upstreamHallImagesCacheTTL       = 2 * time.Minute
	upstreamHallArtifactCacheTTL     = 30 * time.Minute
	upstreamHallMaxCachedArtifacts   = 160
	upstreamHallRateMaxMultiplier    = 100.0
	upstreamHallTickInterval         = 30 * time.Second
)

type storedUpstreamHallSettings struct {
	BaseURL              string  `json:"base_url"`
	HallAPIKey           string  `json:"hall_api_key"`
	ProxyID              *int64  `json:"proxy_id,omitempty"`
	AutoSyncEnabled      bool    `json:"auto_sync_enabled"`
	IntervalMinutes      int     `json:"interval_minutes"`
	DefaultProfitMargin  float64 `json:"default_profit_margin"`
	AutoPauseUnavailable bool    `json:"auto_pause_unavailable"`
}

type UpstreamHallSettingsView struct {
	BaseURL              string     `json:"base_url"`
	HallAPIKeyConfigured bool       `json:"hall_api_key_configured"`
	HallAPIKeyMasked     string     `json:"hall_api_key_masked"`
	ProxyID              *int64     `json:"proxy_id,omitempty"`
	AutoSyncEnabled      bool       `json:"auto_sync_enabled"`
	IntervalMinutes      int        `json:"interval_minutes"`
	DefaultProfitMargin  float64    `json:"default_profit_margin"`
	AutoPauseUnavailable bool       `json:"auto_pause_unavailable"`
	LastSyncAt           *time.Time `json:"last_sync_at,omitempty"`
	LastSyncError        string     `json:"last_sync_error,omitempty"`
}

type UpdateUpstreamHallSettingsInput struct {
	BaseURL              string  `json:"base_url"`
	HallAPIKey           string  `json:"hall_api_key"`
	ClearHallAPIKey      bool    `json:"clear_hall_api_key"`
	ProxyID              *int64  `json:"proxy_id,omitempty"`
	AutoSyncEnabled      bool    `json:"auto_sync_enabled"`
	IntervalMinutes      int     `json:"interval_minutes"`
	DefaultProfitMargin  float64 `json:"default_profit_margin"`
	AutoPauseUnavailable bool    `json:"auto_pause_unavailable"`
}

type UpstreamHallStageStatus struct {
	State           string `json:"state"`
	Model           string `json:"model,omitempty"`
	ReasoningEffort string `json:"reasoning_effort,omitempty"`
	FinishedAt      string `json:"finished_at,omitempty"`
	ReasonCode      string `json:"reason_code,omitempty"`
}

type UpstreamHallDetectionImage struct {
	Status     string `json:"status,omitempty"`
	TitleZH    string `json:"title_zh,omitempty"`
	TitleEN    string `json:"title_en,omitempty"`
	Token      string `json:"token,omitempty"`
	URL        string `json:"url,omitempty"`
	PreviewURL string `json:"preview_url,omitempty"`
}

type UpstreamHallDetectionText struct {
	Question string `json:"question,omitempty"`
	Answer   string `json:"answer,omitempty"`
	Result   *bool  `json:"result,omitempty"`
}

type UpstreamHallDetectionDetail struct {
	Status     string                      `json:"status"`
	Model      string                      `json:"model,omitempty"`
	UserReason string                      `json:"user_reason,omitempty"`
	DetectedAt string                      `json:"detected_at,omitempty"`
	Detection  *UpstreamHallStageStatus    `json:"detection_stage,omitempty"`
	ImageStage *UpstreamHallStageStatus    `json:"image_stage,omitempty"`
	TextStage  *UpstreamHallStageStatus    `json:"text_stage,omitempty"`
	Image      *UpstreamHallDetectionImage `json:"image,omitempty"`
	Text       *UpstreamHallDetectionText  `json:"text,omitempty"`
}

type UpstreamHallImageRecord struct {
	ID             string                     `json:"id"`
	PublishedAt    string                     `json:"published_at"`
	Verification   string                     `json:"verification,omitempty"`
	CombinedState  string                     `json:"combined_state,omitempty"`
	DetectionState string                     `json:"detection_state,omitempty"`
	ImageState     string                     `json:"image_state,omitempty"`
	TextState      string                     `json:"text_state,omitempty"`
	Image          UpstreamHallDetectionImage `json:"image"`
}

type UpstreamHallModelChip struct {
	Model  string `json:"model"`
	Alias  string `json:"alias,omitempty"`
	Health string `json:"health,omitempty"`
}

type UpstreamHallCardMetrics struct {
	EffectiveMultiplier      float64                 `json:"effective_multiplier,omitempty"`
	EffectivePricePerMillion float64                 `json:"effective_price_per_million,omitempty"`
	UnitPrice1K              float64                 `json:"unit_price_1k,omitempty"`
	Stars                    float64                 `json:"stars,omitempty"`
	Votes                    int                     `json:"votes,omitempty"`
	PopularityShare          float64                 `json:"popularity_share,omitempty"`
	IsPopular                bool                    `json:"is_popular,omitempty"`
	IsImageGroup             bool                    `json:"is_image_group,omitempty"`
	ToolStatus               string                  `json:"tool_status,omitempty"` // passed | partial | failed
	PassedTools              []string                `json:"passed_tools,omitempty"`
	AvgLatencyMs             float64                 `json:"avg_latency_ms,omitempty"`
	SpeedScore               float64                 `json:"speed_score,omitempty"`
	ScoreMultiplier          float64                 `json:"score_multiplier,omitempty"`
	ScoreEffectivePrice      float64                 `json:"score_effective_price,omitempty"`
	ScoreCacheHit            float64                 `json:"score_cache_hit,omitempty"`
	ScoreSuccess             float64                 `json:"score_success,omitempty"`
	CacheHitRate1h           float64                 `json:"cache_hit_rate_1h,omitempty"` // 0..1
	SuccessRate1h            float64                 `json:"success_rate_1h,omitempty"`   // 0..1
	TPS1h                    float64                 `json:"tps_1h,omitempty"`
	CombinedGrid             string                  `json:"combined_grid,omitempty"`
	ModelChips               []UpstreamHallModelChip `json:"model_chips,omitempty"`
	LatencyPoints            []float64               `json:"latency_points,omitempty"`
}

type UpstreamHallPublicGroupDetection struct {
	GroupID          int64                        `json:"group_id"`
	GroupName        string                       `json:"group_name"`
	GroupDescription string                       `json:"group_description,omitempty"`
	Platform         string                       `json:"platform"`
	RateMultiplier   float64                      `json:"rate_multiplier"`
	Available        bool                         `json:"available"`
	Models           []string                     `json:"models,omitempty"`
	Detection        *UpstreamHallDetectionDetail `json:"detection,omitempty"`
	Metrics          *UpstreamHallCardMetrics     `json:"metrics,omitempty"`
}

type UpstreamHallBinding struct {
	UpstreamBaseURL      string                       `json:"upstream_base_url"`
	UpstreamGroupID      int64                        `json:"upstream_group_id"`
	UpstreamCode         string                       `json:"upstream_code"`
	UpstreamPlatform     string                       `json:"upstream_platform"`
	LocalGroupID         int64                        `json:"local_group_id"`
	ProfitMargin         float64                      `json:"profit_margin"`
	SyncModels           bool                         `json:"sync_models"`
	AutoSyncPrice        bool                         `json:"auto_sync_price"`
	AutoPauseUnavailable bool                         `json:"auto_pause_unavailable"`
	PausedByHall         bool                         `json:"paused_by_hall,omitempty"`
	LastUpstreamRate        float64                      `json:"last_upstream_rate"`
	LastSaleRate            float64                      `json:"last_sale_rate"`
	LastAvailable           bool                         `json:"last_available"`
	LastAvailabilityUnknown bool                         `json:"last_availability_unknown,omitempty"`
	LastSyncedAt            *time.Time                   `json:"last_synced_at,omitempty"`
	LastSyncError        string                       `json:"last_sync_error,omitempty"`
	Detection            *UpstreamHallDetectionDetail `json:"detection,omitempty"`
	Metrics              *UpstreamHallCardMetrics     `json:"metrics,omitempty"`
}

type UpstreamHallBindingView struct {
	AccountID                int64   `json:"account_id"`
	AccountName              string  `json:"account_name"`
	AccountPlatform          string  `json:"account_platform"`
	AccountStatus            string  `json:"account_status"`
	Schedulable              bool    `json:"schedulable"`
	AccountRateMultiplier    float64 `json:"account_rate_multiplier"`
	LocalGroupName           string  `json:"local_group_name"`
	LocalGroupRateMultiplier float64 `json:"local_group_rate_multiplier"`
	LocalGroupStatus         string  `json:"local_group_status"`
	UpstreamHallBinding
}

type UpstreamHallCatalogItem struct {
	GroupID              int64                     `json:"group_id"`
	Code                 string                    `json:"code"`
	PublicDetail         string                    `json:"public_detail"`
	Platform             string                    `json:"platform"`
	SubscriptionType     string                    `json:"subscription_type"`
	RateMultiplier       float64                      `json:"rate_multiplier"`
	Available            bool                         `json:"available"`
	AvailabilityUnknown  bool                         `json:"availability_unknown,omitempty"`
	VisibleInHall        bool                         `json:"visible_in_hall"`
	Models               []string                  `json:"models"`
	AvgTTFTMs            float64                   `json:"avg_ttft_ms"`
	OutputTPS            float64                   `json:"output_tps"`
	ProbeSuccessRate6h   float64                   `json:"probe_success_rate_6h"`
	CacheHitRate         float64                   `json:"cache_hit_rate"`
	ModelDetectionStatus string                       `json:"model_detection_status,omitempty"`
	ModelDetectionModel  string                       `json:"model_detection_model,omitempty"`
	Detection            *UpstreamHallDetectionDetail `json:"detection,omitempty"`
	Metrics              *UpstreamHallCardMetrics     `json:"metrics,omitempty"`
	Warnings             []string                     `json:"warnings,omitempty"`
	LocalBindings        []UpstreamHallBindingView    `json:"local_bindings,omitempty"`
}

// IsServiceable returns true when upstream actively probed the group as online,
// or when upstream's probe cache expired (availability_unknown) while the group remains visible in the Hall.
func (it UpstreamHallCatalogItem) IsServiceable() bool {
	return it.Available || (it.AvailabilityUnknown && it.VisibleInHall)
}

type UpstreamHallCatalogResponse struct {
	BaseURL     string                    `json:"base_url"`
	Range       string                    `json:"range"`
	GeneratedAt string                    `json:"generated_at"`
	FetchedAt   time.Time                 `json:"fetched_at"`
	Total       int                       `json:"total"`
	Items       []UpstreamHallCatalogItem `json:"items"`
}

type UpsertUpstreamHallBindingInput struct {
	UpstreamGroupID      int64   `json:"upstream_group_id"`
	AccountID            int64   `json:"account_id"`
	AccountName          string  `json:"account_name"`
	APIKey               string  `json:"api_key"`
	Concurrency          int     `json:"concurrency"`
	Priority             int     `json:"priority"`
	ProxyID              *int64  `json:"proxy_id"`
	ReplaceGroups        bool    `json:"replace_groups"`
	LocalGroupID         int64   `json:"local_group_id"`
	GroupName            string  `json:"group_name"`
	GroupDescription     string  `json:"group_description"`
	IsExclusive          bool    `json:"is_exclusive"`
	ProfitMargin         float64 `json:"profit_margin"`
	SyncModels           bool    `json:"sync_models"`
	AutoSyncPrice        bool    `json:"auto_sync_price"`
	AutoPauseUnavailable bool    `json:"auto_pause_unavailable"`
}

type UpstreamHallSyncResult struct {
	TotalBound      int       `json:"total_bound"`
	UpdatedAccounts int       `json:"updated_accounts"`
	UpdatedGroups   int       `json:"updated_groups"`
	PausedAccounts  int       `json:"paused_accounts"`
	ResumedAccounts int       `json:"resumed_accounts"`
	FailedCount     int       `json:"failed_count"`
	SyncedAt        time.Time `json:"synced_at"`
}

type cachedHallCatalog struct {
	cacheKey    string
	generatedAt string
	fetchedAt   time.Time
	items       []UpstreamHallCatalogItem
}

type cachedHallImages struct {
	fetchedAt time.Time
	items     []UpstreamHallImageRecord
}

type cachedHallArtifact struct {
	data        []byte
	contentType string
	fetchedAt   time.Time
}

type UpstreamHallService struct {
	settingRepo        SettingRepository
	accountRepo        AccountRepository
	adminService       AdminService
	accountTestService *AccountTestService

	catalogMu      sync.RWMutex
	catalogCache   *cachedHallCatalog
	catalogByRange map[string]*cachedHallCatalog
	catalogSF      singleflight.Group

	mediaMu        sync.RWMutex
	imagesCache    map[string]*cachedHallImages
	artifactCache  map[string]*cachedHallArtifact
	artifactOrder  []string
	allowedTokens  sync.Map
	mediaSF        singleflight.Group

	syncMu        sync.Mutex
	statusMu      sync.RWMutex
	lastSyncAt    *time.Time
	lastSyncError string
	lastAutoRunAt time.Time

	lifecycleMu sync.Mutex
	cancel      context.CancelFunc
	wg          sync.WaitGroup
}

func NewUpstreamHallService(
	settingRepo SettingRepository,
	accountRepo AccountRepository,
	adminService AdminService,
	accountTestService *AccountTestService,
) *UpstreamHallService {
	return &UpstreamHallService{
		settingRepo:        settingRepo,
		accountRepo:        accountRepo,
		adminService:       adminService,
		accountTestService: accountTestService,
		catalogByRange:     make(map[string]*cachedHallCatalog),
		imagesCache:        make(map[string]*cachedHallImages),
		artifactCache:      make(map[string]*cachedHallArtifact),
	}
}

func (s *UpstreamHallService) Start() {
	if s == nil {
		return
	}
	s.lifecycleMu.Lock()
	if s.cancel != nil {
		s.lifecycleMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.wg.Add(1)
	s.lifecycleMu.Unlock()

	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(upstreamHallTickInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.runAutoSyncTick(ctx)
			}
		}
	}()
}

func (s *UpstreamHallService) Stop() {
	if s == nil {
		return
	}
	s.lifecycleMu.Lock()
	cancel := s.cancel
	s.cancel = nil
	s.lifecycleMu.Unlock()
	if cancel != nil {
		cancel()
	}
	s.wg.Wait()
}

func (s *UpstreamHallService) runAutoSyncTick(ctx context.Context) {
	cfg, err := s.loadSettings(ctx)
	if err != nil || !cfg.AutoSyncEnabled || strings.TrimSpace(cfg.HallAPIKey) == "" {
		return
	}
	interval := time.Duration(cfg.IntervalMinutes) * time.Minute
	s.statusMu.RLock()
	lastRun := s.lastAutoRunAt
	s.statusMu.RUnlock()
	if !lastRun.IsZero() && time.Since(lastRun) < interval {
		return
	}

	s.statusMu.Lock()
	s.lastAutoRunAt = time.Now()
	s.statusMu.Unlock()

	syncCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if _, syncErr := s.syncBindings(syncCtx, false); syncErr != nil {
		slog.Warn("upstream_hall: auto sync failed", "error", syncErr)
	}
}

func defaultStoredUpstreamHallSettings() storedUpstreamHallSettings {
	return storedUpstreamHallSettings{
		BaseURL:              defaultUpstreamHallBaseURL,
		AutoSyncEnabled:      true,
		IntervalMinutes:      defaultUpstreamHallIntervalMinutes,
		DefaultProfitMargin:  defaultUpstreamHallProfitMargin,
		AutoPauseUnavailable: true,
	}
}

func (s *UpstreamHallService) loadSettings(ctx context.Context) (storedUpstreamHallSettings, error) {
	cfg := defaultStoredUpstreamHallSettings()
	if s == nil || s.settingRepo == nil {
		return cfg, nil
	}
	raw, err := s.settingRepo.GetValue(ctx, SettingKeyUpstreamHallSync)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("read upstream hall settings: %w", err)
	}
	if strings.TrimSpace(raw) == "" {
		return cfg, nil
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return cfg, fmt.Errorf("parse upstream hall settings: %w", err)
	}
	if strings.TrimSpace(cfg.BaseURL) == "" {
		cfg.BaseURL = defaultUpstreamHallBaseURL
	}
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if cfg.IntervalMinutes < minUpstreamHallIntervalMinutes {
		cfg.IntervalMinutes = defaultUpstreamHallIntervalMinutes
	}
	if cfg.IntervalMinutes > maxUpstreamHallIntervalMinutes {
		cfg.IntervalMinutes = maxUpstreamHallIntervalMinutes
	}
	if cfg.DefaultProfitMargin < 0 || math.IsNaN(cfg.DefaultProfitMargin) || math.IsInf(cfg.DefaultProfitMargin, 0) {
		cfg.DefaultProfitMargin = 0
	}
	return cfg, nil
}

func (s *UpstreamHallService) validateBaseURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		trimmed = defaultUpstreamHallBaseURL
	}
	trimmed = strings.TrimRight(trimmed, "/")
	if s != nil && s.accountTestService != nil {
		validated, err := s.accountTestService.validateUpstreamBaseURL(trimmed)
		if err != nil {
			return "", infraerrors.BadRequest("UPSTREAM_HALL_INVALID_BASE_URL", "invalid upstream hall base_url: "+err.Error())
		}
		return strings.TrimRight(validated, "/"), nil
	}
	return trimmed, nil
}

func (s *UpstreamHallService) toSettingsView(cfg storedUpstreamHallSettings) *UpstreamHallSettingsView {
	s.statusMu.RLock()
	lastAt := s.lastSyncAt
	lastErr := s.lastSyncError
	s.statusMu.RUnlock()
	key := strings.TrimSpace(cfg.HallAPIKey)
	return &UpstreamHallSettingsView{
		BaseURL:              cfg.BaseURL,
		HallAPIKeyConfigured: key != "",
		HallAPIKeyMasked:     maskHallSecret(key),
		ProxyID:              cfg.ProxyID,
		AutoSyncEnabled:      cfg.AutoSyncEnabled,
		IntervalMinutes:      cfg.IntervalMinutes,
		DefaultProfitMargin:  roundHallRate(cfg.DefaultProfitMargin),
		AutoPauseUnavailable: cfg.AutoPauseUnavailable,
		LastSyncAt:           lastAt,
		LastSyncError:        lastErr,
	}
}

func (s *UpstreamHallService) GetSettings(ctx context.Context) (*UpstreamHallSettingsView, error) {
	cfg, err := s.loadSettings(ctx)
	if err != nil {
		return nil, err
	}
	return s.toSettingsView(cfg), nil
}

func (s *UpstreamHallService) UpdateSettings(ctx context.Context, input UpdateUpstreamHallSettingsInput) (*UpstreamHallSettingsView, error) {
	if s == nil || s.settingRepo == nil {
		return nil, infraerrors.ServiceUnavailable("UPSTREAM_HALL_UNAVAILABLE", "setting repository is unavailable")
	}
	baseURL, err := s.validateBaseURL(input.BaseURL)
	if err != nil {
		return nil, err
	}
	if input.IntervalMinutes < minUpstreamHallIntervalMinutes || input.IntervalMinutes > maxUpstreamHallIntervalMinutes {
		return nil, infraerrors.BadRequest(
			"UPSTREAM_HALL_INVALID_INTERVAL",
			fmt.Sprintf("interval_minutes must be between %d and %d", minUpstreamHallIntervalMinutes, maxUpstreamHallIntervalMinutes),
		)
	}
	if err := validateHallProfitMargin(input.DefaultProfitMargin); err != nil {
		return nil, err
	}

	existing, err := s.loadSettings(ctx)
	if err != nil {
		return nil, err
	}
	hallKey := existing.HallAPIKey
	if input.ClearHallAPIKey {
		hallKey = ""
	} else if trimmedKey := strings.TrimSpace(input.HallAPIKey); trimmedKey != "" {
		hallKey = trimmedKey
	}

	var proxyID *int64
	if input.ProxyID != nil && *input.ProxyID > 0 {
		if s.adminService != nil {
			if _, proxyErr := s.adminService.GetProxy(ctx, *input.ProxyID); proxyErr != nil {
				return nil, proxyErr
			}
		}
		pid := *input.ProxyID
		proxyID = &pid
	}

	updated := storedUpstreamHallSettings{
		BaseURL:              baseURL,
		HallAPIKey:           hallKey,
		ProxyID:              proxyID,
		AutoSyncEnabled:      input.AutoSyncEnabled,
		IntervalMinutes:      input.IntervalMinutes,
		DefaultProfitMargin:  roundHallRate(input.DefaultProfitMargin),
		AutoPauseUnavailable: input.AutoPauseUnavailable,
	}
	raw, err := json.Marshal(updated)
	if err != nil {
		return nil, fmt.Errorf("marshal upstream hall settings: %w", err)
	}
	if err := s.settingRepo.Set(ctx, SettingKeyUpstreamHallSync, string(raw)); err != nil {
		return nil, fmt.Errorf("save upstream hall settings: %w", err)
	}

	// Invalidate catalog cache if target host, proxy, or credential changed.
	newCacheKey := hallCatalogCacheKey(updated.BaseURL, updated.HallAPIKey, updated.ProxyID)
	s.catalogMu.Lock()
	if s.catalogCache != nil && s.catalogCache.cacheKey != newCacheKey {
		s.catalogCache = nil
		s.catalogByRange = make(map[string]*cachedHallCatalog)
	}
	s.catalogMu.Unlock()

	return s.toSettingsView(updated), nil
}

type hallAPIEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    hallAPIDataBody `json:"data"`
}

type hallAPIDataBody struct {
	GeneratedAt string            `json:"generated_at"`
	Total       int               `json:"total"`
	Items       []json.RawMessage `json:"items"`
}

func hallCatalogCacheKey(baseURL, hallKey string, proxyID *int64) string {
	sum := sha256.Sum256([]byte(hallKey))
	pid := int64(0)
	if proxyID != nil {
		pid = *proxyID
	}
	return fmt.Sprintf("%s|%d|%s", strings.TrimRight(baseURL, "/"), pid, hex.EncodeToString(sum[:8]))
}

func (s *UpstreamHallService) resolveHallProxyURL(ctx context.Context, proxyID *int64, req *http.Request) (string, error) {
	if proxyID != nil && *proxyID > 0 && s.adminService != nil {
		p, err := s.adminService.GetProxy(ctx, *proxyID)
		if err != nil {
			return "", err
		}
		if p != nil {
			return p.URL(), nil
		}
	}
	if req != nil {
		if envProxy, err := http.ProxyFromEnvironment(req); err == nil && envProxy != nil {
			return envProxy.String(), nil
		}
	}
	return "", nil
}

func normalizeHallTimeRange(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "6h":
		return "6h"
	case "24h":
		return "24h"
	case "7d":
		return "7d"
	default:
		return "1h"
	}
}

func (s *UpstreamHallService) fetchRemoteCatalog(ctx context.Context, cfg storedUpstreamHallSettings, forceRefresh bool) (*cachedHallCatalog, error) {
	return s.fetchRemoteCatalogForRange(ctx, cfg, "1h", forceRefresh)
}

func (s *UpstreamHallService) fetchRemoteCatalogForRange(ctx context.Context, cfg storedUpstreamHallSettings, timeRange string, forceRefresh bool) (*cachedHallCatalog, error) {
	if s == nil || s.accountTestService == nil || s.accountTestService.httpUpstream == nil {
		return nil, infraerrors.ServiceUnavailable("UPSTREAM_HALL_TRANSPORT_UNAVAILABLE", "http upstream transport is unavailable")
	}
	hallKey := strings.TrimSpace(cfg.HallAPIKey)
	if hallKey == "" {
		return nil, infraerrors.BadRequest("UPSTREAM_HALL_KEY_REQUIRED", "请先配置大厅只读 API 密钥 (hall_...)")
	}
	baseURL, err := s.validateBaseURL(cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	rng := normalizeHallTimeRange(timeRange)
	baseCacheKey := hallCatalogCacheKey(baseURL, hallKey, cfg.ProxyID)
	rangeKey := baseCacheKey + "|" + rng

	s.catalogMu.RLock()
	cached := s.catalogByRange[rng]
	s.catalogMu.RUnlock()
	if cached != nil && cached.cacheKey == baseCacheKey {
		age := time.Since(cached.fetchedAt)
		if (!forceRefresh && age < upstreamHallCatalogCacheTTL) || (forceRefresh && age < upstreamHallForceRefreshCooldown) {
			return cached, nil
		}
	}

	val, err, _ := s.catalogSF.Do(rangeKey, func() (any, error) {
		s.catalogMu.RLock()
		again := s.catalogByRange[rng]
		s.catalogMu.RUnlock()
		if again != nil && again.cacheKey == baseCacheKey {
			age := time.Since(again.fetchedAt)
			if (!forceRefresh && age < upstreamHallCatalogCacheTTL) || (forceRefresh && age < upstreamHallForceRefreshCooldown) {
				return again, nil
			}
		}

		reqCtx, cancel := context.WithTimeout(ctx, upstreamHallRequestTimeout)
		defer cancel()
		endpoint := fmt.Sprintf("%s/api/v2/public/providers?range=%s&include_media=false", baseURL, rng)
		req, reqErr := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
		if reqErr != nil {
			return nil, infraerrors.BadRequest("UPSTREAM_HALL_REQUEST_INVALID", reqErr.Error())
		}
		req = req.WithContext(WithHTTPUpstreamRedirectsDisabled(WithHTTPUpstreamProfile(req.Context(), HTTPUpstreamProfileDefault)))
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Authorization", "Bearer "+hallKey)

		proxyURL, proxyErr := s.resolveHallProxyURL(reqCtx, cfg.ProxyID, req)
		if proxyErr != nil {
			return nil, proxyErr
		}

		resp, doErr := s.accountTestService.httpUpstream.Do(req, proxyURL, 0, 0)
		if doErr != nil {
			return nil, infraerrors.New(http.StatusBadGateway, "UPSTREAM_HALL_REQUEST_FAILED", "请求上游大厅失败: "+doErr.Error())
		}
		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return nil, infraerrors.BadRequest("UPSTREAM_HALL_AUTH_INVALID", fmt.Sprintf("大厅密钥无效或已停用 (HTTP %d)", resp.StatusCode))
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			retryHint := strings.TrimSpace(resp.Header.Get("Retry-After"))
			if retryHint != "" {
				return nil, infraerrors.TooManyRequests("UPSTREAM_HALL_RATE_LIMITED", "大厅 API 触发限流，请等待 "+retryHint+" 秒后重试")
			}
			return nil, infraerrors.TooManyRequests("UPSTREAM_HALL_RATE_LIMITED", "大厅 API 触发限流，请稍后重试")
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, infraerrors.New(http.StatusBadGateway, "UPSTREAM_HALL_HTTP_ERROR", fmt.Sprintf("上游大厅返回异常状态码 HTTP %d", resp.StatusCode))
		}

		limited := &io.LimitedReader{R: resp.Body, N: upstreamHallMaxBodyBytes + 1}
		var env hallAPIEnvelope
		if decodeErr := json.NewDecoder(limited).Decode(&env); decodeErr != nil {
			if limited.N <= 0 {
				return nil, infraerrors.New(http.StatusBadGateway, "UPSTREAM_HALL_RESPONSE_TOO_LARGE", "上游大厅响应体积超出上限")
			}
			slog.Warn("upstream_hall: decode catalog json failed", "error", decodeErr)
			return nil, infraerrors.New(http.StatusBadGateway, "UPSTREAM_HALL_INVALID_JSON", "解析上游大厅 JSON 失败: "+decodeErr.Error())
		}
		if limited.N <= 0 {
			return nil, infraerrors.New(http.StatusBadGateway, "UPSTREAM_HALL_RESPONSE_TOO_LARGE", "上游大厅响应体积超出上限")
		}
		if env.Code != 0 {
			msg := strings.TrimSpace(env.Message)
			if msg == "" {
				msg = fmt.Sprintf("code=%d", env.Code)
			}
			return nil, infraerrors.New(http.StatusBadGateway, "UPSTREAM_HALL_API_ERROR", "上游大厅接口报错: "+msg)
		}

		items := make([]UpstreamHallCatalogItem, 0, len(env.Data.Items))
		for _, rawBytes := range env.Data.Items {
			parsed := gjson.ParseBytes(rawBytes)
			groupID := parsed.Get("group_id").Int()
			if groupID <= 0 {
				continue
			}
			var models []string
			seen := make(map[string]struct{})
			parsed.Get("group_models").ForEach(func(_, gm gjson.Result) bool {
				var m string
				if gm.IsObject() {
					m = strings.TrimSpace(gm.Get("model").String())
				} else {
					m = strings.TrimSpace(gm.String())
				}
				if m != "" {
					key := strings.ToLower(m)
					if _, exists := seen[key]; !exists {
						seen[key] = struct{}{}
						models = append(models, m)
					}
				}
				return true
			})

			detDetail := parseHallDetectionDetail(parsed.Get("model_detection"), s.allowArtifactToken)
			cardMetrics := parseHallCardMetrics(parsed, models, rng)
			var detStatus, detModel string
			if detDetail != nil {
				detStatus = detDetail.Status
				detModel = detDetail.Model
			}
			var warnings []string
			parsed.Get("badges.warnings").ForEach(func(_, w gjson.Result) bool {
				wID := strings.TrimSpace(w.Get("id").String())
				wStatus := strings.TrimSpace(w.Get("status").String())
				if wID != "" && (wStatus == "" || strings.EqualFold(wStatus, "active")) {
					warnings = append(warnings, wID)
				}
				return true
			})

			cacheRate := 0.0
			if cardMetrics != nil {
				cacheRate = cardMetrics.CacheHitRate1h
			}
			successRate := parsed.Get("probe_success_rate_6h").Float()
			if cardMetrics != nil && cardMetrics.SuccessRate1h > 0 {
				successRate = cardMetrics.SuccessRate1h
			}
			tps := parsed.Get("output_tps").Float()
			if cardMetrics != nil && cardMetrics.TPS1h > 0 {
				tps = cardMetrics.TPS1h
			}

			items = append(items, UpstreamHallCatalogItem{
				GroupID:              groupID,
				Code:                 strings.TrimSpace(parsed.Get("code").String()),
				PublicDetail:         strings.TrimSpace(parsed.Get("public_detail").String()),
				Platform:             strings.ToLower(strings.TrimSpace(parsed.Get("platform").String())),
				SubscriptionType:     strings.ToLower(strings.TrimSpace(parsed.Get("subscription_type").String())),
				RateMultiplier:       roundHallRate(parsed.Get("rate_multiplier").Float()),
				Available:            parsed.Get("available").Bool(),
				AvailabilityUnknown:  parsed.Get("availability_unknown").Bool(),
				VisibleInHall:        parsed.Get("visible_in_hall").Bool(),
				Models:               models,
				AvgTTFTMs:            parsed.Get("avg_ttft_ms").Float(),
				OutputTPS:            tps,
				ProbeSuccessRate6h:   successRate,
				CacheHitRate:         cacheRate,
				ModelDetectionStatus: detStatus,
				ModelDetectionModel:  detModel,
				Detection:            detDetail,
				Metrics:              cardMetrics,
				Warnings:             warnings,
			})
		}

		fresh := &cachedHallCatalog{
			cacheKey:    baseCacheKey,
			generatedAt: env.Data.GeneratedAt,
			fetchedAt:   time.Now().UTC(),
			items:       items,
		}
		s.catalogMu.Lock()
		if s.catalogByRange == nil {
			s.catalogByRange = make(map[string]*cachedHallCatalog)
		}
		s.catalogByRange[rng] = fresh
		if rng == "1h" || s.catalogCache == nil {
			s.catalogCache = fresh
		}
		s.catalogMu.Unlock()
		return fresh, nil
	})
	if err != nil {
		return nil, err
	}
	return val.(*cachedHallCatalog), nil
}

func (s *UpstreamHallService) FetchCatalog(ctx context.Context, timeRange string, forceRefresh bool) (*UpstreamHallCatalogResponse, error) {
	cfg, err := s.loadSettings(ctx)
	if err != nil {
		return nil, err
	}
	rng := normalizeHallTimeRange(timeRange)
	remote, err := s.fetchRemoteCatalogForRange(ctx, cfg, rng, forceRefresh)
	if err != nil {
		return nil, err
	}
	bindings, err := s.ListBindings(ctx)
	if err != nil {
		return nil, err
	}
	bindingsByUpstreamID := make(map[int64][]UpstreamHallBindingView)
	normalizedBase := strings.TrimRight(cfg.BaseURL, "/")
	for _, b := range bindings {
		if strings.EqualFold(strings.TrimRight(b.UpstreamBaseURL, "/"), normalizedBase) {
			bindingsByUpstreamID[b.UpstreamGroupID] = append(bindingsByUpstreamID[b.UpstreamGroupID], b)
		}
	}

	items := make([]UpstreamHallCatalogItem, len(remote.items))
	for i, it := range remote.items {
		copied := it
		if local, ok := bindingsByUpstreamID[it.GroupID]; ok {
			copied.LocalBindings = slices.Clone(local)
		}
		items[i] = copied
	}
	return &UpstreamHallCatalogResponse{
		BaseURL:     normalizedBase,
		Range:       rng,
		GeneratedAt: remote.generatedAt,
		FetchedAt:   remote.fetchedAt,
		Total:       len(items),
		Items:       items,
	}, nil
}

func (s *UpstreamHallService) ListBindings(ctx context.Context) ([]UpstreamHallBindingView, error) {
	if s == nil || s.accountRepo == nil || s.adminService == nil {
		return nil, infraerrors.ServiceUnavailable("UPSTREAM_HALL_UNAVAILABLE", "upstream hall service is unavailable")
	}
	accounts, err := s.accountRepo.ListAllWithFilters(ctx, "", AccountTypeAPIKey, "", "", 0, "")
	if err != nil {
		return nil, fmt.Errorf("list apikey accounts: %w", err)
	}
	groups, err := s.adminService.GetAllGroupsIncludingInactive(ctx)
	if err != nil {
		return nil, fmt.Errorf("list local groups: %w", err)
	}
	groupByID := make(map[int64]Group, len(groups))
	for _, g := range groups {
		groupByID[g.ID] = g
	}

	views := make([]UpstreamHallBindingView, 0)
	for i := range accounts {
		acc := &accounts[i]
		binding := decodeUpstreamHallBinding(acc.Extra)
		if binding == nil {
			continue
		}
		views = append(views, buildUpstreamHallBindingView(acc, binding, groupByID))
	}
	sort.Slice(views, func(i, j int) bool {
		return views[i].AccountID < views[j].AccountID
	})
	return views, nil
}

func buildUpstreamHallBindingView(acc *Account, binding *UpstreamHallBinding, groupByID map[int64]Group) UpstreamHallBindingView {
	accRate := 1.0
	if acc.RateMultiplier != nil {
		accRate = roundHallRate(*acc.RateMultiplier)
	}
	view := UpstreamHallBindingView{
		AccountID:             acc.ID,
		AccountName:           acc.Name,
		AccountPlatform:       acc.Platform,
		AccountStatus:         acc.Status,
		Schedulable:           acc.Schedulable,
		AccountRateMultiplier: accRate,
		UpstreamHallBinding:   *binding,
	}
	if grp, ok := groupByID[binding.LocalGroupID]; ok {
		view.LocalGroupName = grp.Name
		view.LocalGroupRateMultiplier = roundHallRate(grp.RateMultiplier)
		view.LocalGroupStatus = grp.Status
	}
	return view
}

func (s *UpstreamHallService) UpsertBinding(ctx context.Context, input UpsertUpstreamHallBindingInput) (*UpstreamHallBindingView, error) {
	if s == nil || s.accountRepo == nil || s.adminService == nil {
		return nil, infraerrors.ServiceUnavailable("UPSTREAM_HALL_UNAVAILABLE", "upstream hall service is unavailable")
	}
	if input.UpstreamGroupID <= 0 {
		return nil, infraerrors.BadRequest("UPSTREAM_HALL_INVALID_GROUP", "请选择有效的上游大厅分组")
	}
	if err := validateHallProfitMargin(input.ProfitMargin); err != nil {
		return nil, err
	}

	cfg, err := s.loadSettings(ctx)
	if err != nil {
		return nil, err
	}
	baseURL, err := s.validateBaseURL(cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	remote, err := s.fetchRemoteCatalog(ctx, cfg, false)
	if err != nil {
		return nil, err
	}

	var targetItem *UpstreamHallCatalogItem
	for i := range remote.items {
		if remote.items[i].GroupID == input.UpstreamGroupID {
			targetItem = &remote.items[i]
			break
		}
	}
	if targetItem == nil {
		// Retry once with forced refresh in case the group was newly added upstream.
		remote, err = s.fetchRemoteCatalog(ctx, cfg, true)
		if err != nil {
			return nil, err
		}
		for i := range remote.items {
			if remote.items[i].GroupID == input.UpstreamGroupID {
				targetItem = &remote.items[i]
				break
			}
		}
	}
	if targetItem == nil {
		return nil, infraerrors.NotFound("UPSTREAM_HALL_GROUP_NOT_FOUND", fmt.Sprintf("上游大厅未找到分组 #%d", input.UpstreamGroupID))
	}
	if err := validateUpstreamHallRate(targetItem.RateMultiplier); err != nil {
		return nil, err
	}

	platform, err := normalizeHallConcretePlatform(targetItem.Platform)
	if err != nil {
		return nil, err
	}

	costRate := roundHallRate(targetItem.RateMultiplier)
	profitMargin := roundHallRate(input.ProfitMargin)
	saleRate := roundHallRate(costRate + profitMargin)
	if saleRate <= 0 {
		return nil, infraerrors.BadRequest("UPSTREAM_HALL_ZERO_SALE_RATE", "本地销售倍率必须大于 0（请设置大于 0 的固定利润加点）")
	}

	trimmedAPIKey := strings.TrimSpace(input.APIKey)
	var existingAccount *Account
	var prevBinding *UpstreamHallBinding
	if input.AccountID > 0 {
		existingAccount, err = s.adminService.GetAccount(ctx, input.AccountID)
		if err != nil {
			return nil, err
		}
		if existingAccount.Type != AccountTypeAPIKey {
			return nil, infraerrors.BadRequest("UPSTREAM_HALL_ACCOUNT_TYPE_INVALID", "仅支持绑定 API Key 类型的账号")
		}
		if existingAccount.Platform != platform {
			return nil, infraerrors.BadRequest(
				"UPSTREAM_HALL_PLATFORM_MISMATCH",
				fmt.Sprintf("所选账号平台 (%s) 与上游分组平台 (%s) 不一致", existingAccount.Platform, platform),
			)
		}
		prevBinding = decodeUpstreamHallBinding(existingAccount.Extra)
	} else if trimmedAPIKey == "" {
		return nil, infraerrors.BadRequest("UPSTREAM_HALL_ACCOUNT_KEY_REQUIRED", "新建本地账号必须填写上游推理密钥 (sk-...)")
	}

	if input.LocalGroupID > 0 {
		existingGroup, grpErr := s.adminService.GetGroup(ctx, input.LocalGroupID)
		if grpErr != nil {
			return nil, grpErr
		}
		if existingGroup.Platform != platform && existingGroup.Platform != PlatformComposite {
			return nil, infraerrors.BadRequest(
				"UPSTREAM_HALL_GROUP_PLATFORM_MISMATCH",
				fmt.Sprintf("本地分组平台 (%s) 与上游分组平台 (%s) 不一致", existingGroup.Platform, platform),
			)
		}
	}

	allowlist := buildHallGroupModelAllowlist(input.SyncModels, targetItem.Models)
	var localGroup *Group
	createdNewGroup := false
	if input.LocalGroupID == 0 {
		groupName := strings.TrimSpace(input.GroupName)
		if groupName == "" {
			groupName = targetItem.Code
		}
		if groupName == "" {
			groupName = fmt.Sprintf("%s-hall-%d", platform, targetItem.GroupID)
		}
		groupDesc := strings.TrimSpace(input.GroupDescription)
		if groupDesc == "" {
			groupDesc = targetItem.PublicDetail
		}
		localGroup, err = s.adminService.CreateGroup(ctx, &CreateGroupInput{
			Name:             groupName,
			Description:      groupDesc,
			Platform:         platform,
			RateMultiplier:   saleRate,
			IsExclusive:      input.IsExclusive,
			SubscriptionType: SubscriptionTypeStandard,
			ModelAllowlist:   allowlist,
		})
		if err != nil {
			return nil, err
		}
		createdNewGroup = true
	} else {
		updGrp := &UpdateGroupInput{
			RateMultiplier: &saleRate,
		}
		if input.SyncModels && len(targetItem.Models) > 0 {
			updGrp.ModelAllowlist = &allowlist
		} else if prevBinding != nil && prevBinding.LocalGroupID == input.LocalGroupID && prevBinding.SyncModels && !input.SyncModels {
			disabled := GroupModelAllowlist{Enabled: false}
			updGrp.ModelAllowlist = &disabled
		}
		localGroup, err = s.adminService.UpdateGroup(ctx, input.LocalGroupID, updGrp)
		if err != nil {
			return nil, err
		}
	}

	var account *Account
	if input.AccountID == 0 {
		accName := strings.TrimSpace(input.AccountName)
		if accName == "" {
			accName = targetItem.Code
		}
		if accName == "" {
			accName = fmt.Sprintf("%s-hall-%d", platform, targetItem.GroupID)
		}
		concurrency := input.Concurrency
		if concurrency <= 0 {
			concurrency = 10
		}
		priority := input.Priority
		if priority <= 0 {
			priority = 50
		}
		creds := map[string]any{
			"base_url": baseURL,
			"api_key":  trimmedAPIKey,
		}
		extra := map[string]any{}
		if platform == PlatformOpenAI {
			extra["openai_passthrough"] = true
		}
		account, err = s.adminService.CreateAccount(ctx, &CreateAccountInput{
			Name:                  accName,
			Platform:              platform,
			Type:                  AccountTypeAPIKey,
			Credentials:           creds,
			Extra:                 extra,
			ProxyID:               input.ProxyID,
			Concurrency:           concurrency,
			Priority:              priority,
			RateMultiplier:        &costRate,
			GroupIDs:              []int64{localGroup.ID},
			SkipDefaultGroupBind:  true,
			SkipMixedChannelCheck: true,
		})
		if err != nil {
			if createdNewGroup {
				_ = s.adminService.DeleteGroupIfEmpty(ctx, localGroup.ID)
			}
			return nil, err
		}
	} else {
		var groupIDs []int64
		if input.ReplaceGroups {
			groupIDs = []int64{localGroup.ID}
		} else {
			groupIDs = mergeUniquePositiveIDs(existingAccount.GroupIDs, localGroup.ID)
		}
		falseVal := false
		updAcc := &UpdateAccountInput{
			Name:                  strings.TrimSpace(input.AccountName),
			RateMultiplier:        &costRate,
			RateSyncEnabled:       &falseVal,
			GroupIDs:              &groupIDs,
			SkipMixedChannelCheck: true,
		}
		if trimmedAPIKey != "" {
			creds := make(map[string]any, len(existingAccount.Credentials)+2)
			maps.Copy(creds, existingAccount.Credentials)
			creds["base_url"] = baseURL
			creds["api_key"] = trimmedAPIKey
			updAcc.Credentials = creds
		}
		account, err = s.adminService.UpdateAccount(ctx, existingAccount.ID, updAcc)
		if err != nil {
			if createdNewGroup {
				_ = s.adminService.DeleteGroupIfEmpty(ctx, localGroup.ID)
			}
			return nil, err
		}
	}

	serviceable := targetItem.IsServiceable()
	pausedByHall := false
	if input.AutoPauseUnavailable && !serviceable {
		pausedByHall = true
		if account.Schedulable {
			if updatedAcc, pauseErr := s.adminService.SetAccountSchedulable(ctx, account.ID, false); pauseErr == nil && updatedAcc != nil {
				account = updatedAcc
			}
		}
	} else if serviceable && !account.Schedulable && (prevBinding == nil || prevBinding.PausedByHall) {
		if updatedAcc, resumeErr := s.adminService.SetAccountSchedulable(ctx, account.ID, true); resumeErr == nil && updatedAcc != nil {
			account = updatedAcc
		}
	}

	now := time.Now().UTC()
	binding := &UpstreamHallBinding{
		UpstreamBaseURL:         baseURL,
		UpstreamGroupID:         targetItem.GroupID,
		UpstreamCode:            targetItem.Code,
		UpstreamPlatform:        platform,
		LocalGroupID:            localGroup.ID,
		ProfitMargin:            profitMargin,
		SyncModels:              input.SyncModels,
		AutoSyncPrice:           input.AutoSyncPrice,
		AutoPauseUnavailable:    input.AutoPauseUnavailable,
		PausedByHall:            pausedByHall,
		LastUpstreamRate:        costRate,
		LastSaleRate:            saleRate,
		LastAvailable:           serviceable,
		LastAvailabilityUnknown: !targetItem.Available && targetItem.AvailabilityUnknown && targetItem.VisibleInHall,
		LastSyncedAt:            &now,
		Detection:               targetItem.Detection,
		Metrics:                 targetItem.Metrics,
	}
	if err := s.accountRepo.UpdateExtra(ctx, account.ID, map[string]any{
		UpstreamHallBindingExtraKey: binding,
	}); err != nil {
		return nil, fmt.Errorf("persist upstream hall binding: %w", err)
	}

	view := buildUpstreamHallBindingView(account, binding, map[int64]Group{
		localGroup.ID: *localGroup,
	})
	return &view, nil
}

func (s *UpstreamHallService) RemoveBinding(ctx context.Context, accountID int64) error {
	if s == nil || s.accountRepo == nil {
		return infraerrors.ServiceUnavailable("UPSTREAM_HALL_UNAVAILABLE", "upstream hall service is unavailable")
	}
	if accountID <= 0 {
		return infraerrors.BadRequest("INVALID_ACCOUNT_ID", "invalid account_id")
	}
	if _, err := s.accountRepo.GetByID(ctx, accountID); err != nil {
		return err
	}
	return s.accountRepo.UpdateExtra(ctx, accountID, map[string]any{
		UpstreamHallBindingExtraKey: nil,
	})
}

func (s *UpstreamHallService) SyncNow(ctx context.Context) (*UpstreamHallSyncResult, error) {
	return s.syncBindings(ctx, true)
}

type pendingHallGroupUpdate struct {
	saleRate       float64
	hasAvailable   bool
	syncModels     bool
	allowlistItems []string
}

func (s *UpstreamHallService) syncBindings(ctx context.Context, forceRefresh bool) (*UpstreamHallSyncResult, error) {
	if s == nil || s.accountRepo == nil || s.adminService == nil {
		return nil, infraerrors.ServiceUnavailable("UPSTREAM_HALL_UNAVAILABLE", "upstream hall service is unavailable")
	}
	s.syncMu.Lock()
	defer s.syncMu.Unlock()

	recordStatus := func(at time.Time, err error) {
		s.statusMu.Lock()
		s.lastSyncAt = &at
		if err != nil {
			s.lastSyncError = err.Error()
		} else {
			s.lastSyncError = ""
		}
		s.statusMu.Unlock()
	}

	cfg, err := s.loadSettings(ctx)
	if err != nil {
		recordStatus(time.Now().UTC(), err)
		return nil, err
	}
	remote, err := s.fetchRemoteCatalog(ctx, cfg, forceRefresh)
	if err != nil {
		recordStatus(time.Now().UTC(), err)
		return nil, err
	}

	itemByID := make(map[int64]UpstreamHallCatalogItem, len(remote.items))
	for _, it := range remote.items {
		itemByID[it.GroupID] = it
	}

	accounts, err := s.accountRepo.ListAllWithFilters(ctx, "", AccountTypeAPIKey, "", "", 0, "")
	if err != nil {
		recordStatus(time.Now().UTC(), err)
		return nil, fmt.Errorf("list apikey accounts: %w", err)
	}
	groups, err := s.adminService.GetAllGroupsIncludingInactive(ctx)
	if err != nil {
		recordStatus(time.Now().UTC(), err)
		return nil, fmt.Errorf("list local groups: %w", err)
	}
	groupByID := make(map[int64]Group, len(groups))
	for _, g := range groups {
		groupByID[g.ID] = g
	}

	now := time.Now().UTC()
	res := &UpstreamHallSyncResult{SyncedAt: now}
	normalizedBase := strings.TrimRight(cfg.BaseURL, "/")
	groupTargets := make(map[int64]*pendingHallGroupUpdate)

	for i := range accounts {
		acc := &accounts[i]
		binding := decodeUpstreamHallBinding(acc.Extra)
		if binding == nil {
			continue
		}
		if binding.UpstreamBaseURL != "" && !strings.EqualFold(strings.TrimRight(binding.UpstreamBaseURL, "/"), normalizedBase) {
			continue
		}
		res.TotalBound++

		item, exists := itemByID[binding.UpstreamGroupID]
		available := exists && item.IsServiceable()
		binding.LastAvailable = available
		binding.LastAvailabilityUnknown = exists && !item.Available && item.AvailabilityUnknown && item.VisibleInHall
		binding.LastSyncedAt = &now
		binding.LastSyncError = ""

		if binding.AutoPauseUnavailable {
			if !available {
				if acc.Schedulable {
					if _, pauseErr := s.adminService.SetAccountSchedulable(ctx, acc.ID, false); pauseErr != nil {
						binding.LastSyncError = pauseErr.Error()
						res.FailedCount++
					} else {
						binding.PausedByHall = true
						res.PausedAccounts++
					}
				} else {
					binding.PausedByHall = true
				}
			} else if !acc.Schedulable && binding.PausedByHall {
				if _, resumeErr := s.adminService.SetAccountSchedulable(ctx, acc.ID, true); resumeErr != nil {
					binding.LastSyncError = resumeErr.Error()
					res.FailedCount++
				} else {
					binding.PausedByHall = false
					res.ResumedAccounts++
				}
			}
		}

		if exists {
			binding.UpstreamCode = item.Code
			if item.Detection != nil {
				binding.Detection = item.Detection
			}
			if item.Metrics != nil {
				binding.Metrics = item.Metrics
			}
			if rateErr := validateUpstreamHallRate(item.RateMultiplier); rateErr != nil {
				binding.LastSyncError = rateErr.Error()
				res.FailedCount++
			} else {
				newCost := roundHallRate(item.RateMultiplier)
				newSale := roundHallRate(newCost + binding.ProfitMargin)
				binding.LastUpstreamRate = newCost
				if newSale > 0 {
					binding.LastSaleRate = newSale
				}

				if binding.AutoSyncPrice {
					curCost := -1.0
					if acc.RateMultiplier != nil {
						curCost = *acc.RateMultiplier
					}
					if math.Abs(curCost-newCost) >= 0.00005 {
						falseVal := false
						if _, updErr := s.adminService.UpdateAccount(ctx, acc.ID, &UpdateAccountInput{
							RateMultiplier:  &newCost,
							RateSyncEnabled: &falseVal,
						}); updErr != nil {
							binding.LastSyncError = updErr.Error()
							res.FailedCount++
						} else {
							res.UpdatedAccounts++
						}
					}

					if newSale > 0 && binding.LocalGroupID > 0 {
						agg, ok := groupTargets[binding.LocalGroupID]
						if !ok {
							agg = &pendingHallGroupUpdate{}
							groupTargets[binding.LocalGroupID] = agg
						}
						// Prefer max sale rate among available bound accounts so multi-account
						// groups never sell below any active upstream account's cost + margin.
						if available {
							if !agg.hasAvailable || newSale > agg.saleRate {
								agg.saleRate = newSale
							}
							agg.hasAvailable = true
						} else if !agg.hasAvailable && newSale > agg.saleRate {
							agg.saleRate = newSale
						}
						if binding.SyncModels && len(item.Models) > 0 {
							agg.syncModels = true
							agg.allowlistItems = mergeUniqueStrings(agg.allowlistItems, item.Models)
						}
					}
				}
			}
		} else if binding.LastSyncError == "" {
			binding.LastSyncError = "上游大厅已下架或隐藏该分组"
		}

		if extraErr := s.accountRepo.UpdateExtra(ctx, acc.ID, map[string]any{
			UpstreamHallBindingExtraKey: binding,
		}); extraErr != nil {
			slog.Warn("upstream_hall: persist account binding state failed", "account_id", acc.ID, "error", extraErr)
		}
	}

	for groupID, target := range groupTargets {
		grp, exists := groupByID[groupID]
		if !exists || target.saleRate <= 0 {
			continue
		}
		rateChanged := math.Abs(grp.RateMultiplier-target.saleRate) >= 0.00005
		var nextAllowlist *GroupModelAllowlist
		if target.syncModels && len(target.allowlistItems) > 0 {
			candidate := buildHallGroupModelAllowlist(true, target.allowlistItems)
			if !sameHallModelAllowlist(grp.ModelAllowlist, candidate) {
				nextAllowlist = &candidate
			}
		}
		if !rateChanged && nextAllowlist == nil {
			continue
		}
		updInput := &UpdateGroupInput{}
		if rateChanged {
			rate := target.saleRate
			updInput.RateMultiplier = &rate
		}
		if nextAllowlist != nil {
			updInput.ModelAllowlist = nextAllowlist
		}
		if _, grpErr := s.adminService.UpdateGroup(ctx, groupID, updInput); grpErr != nil {
			slog.Warn("upstream_hall: sync local group failed", "group_id", groupID, "error", grpErr)
			res.FailedCount++
		} else {
			res.UpdatedGroups++
		}
	}

	recordStatus(now, nil)
	return res, nil
}

func decodeUpstreamHallBinding(extra map[string]any) *UpstreamHallBinding {
	if len(extra) == 0 {
		return nil
	}
	raw, exists := extra[UpstreamHallBindingExtraKey]
	if !exists || raw == nil {
		return nil
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var out UpstreamHallBinding
	if err := json.Unmarshal(b, &out); err != nil || out.UpstreamGroupID <= 0 {
		return nil
	}
	return &out
}

func roundHallRate(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*10000) / 10000
}

func validateHallProfitMargin(margin float64) error {
	if math.IsNaN(margin) || math.IsInf(margin, 0) || margin < 0 || margin > upstreamHallRateMaxMultiplier {
		return infraerrors.BadRequest(
			"UPSTREAM_HALL_INVALID_PROFIT_MARGIN",
			fmt.Sprintf("固定利润加点必须在 0 ~ %.0f 之间", upstreamHallRateMaxMultiplier),
		)
	}
	return nil
}

func validateUpstreamHallRate(rate float64) error {
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0 || rate > upstreamHallRateMaxMultiplier {
		return infraerrors.New(http.StatusBadGateway,
			"UPSTREAM_HALL_ABNORMAL_RATE",
			fmt.Sprintf("上游分组倍率异常 (%.4f)，已拒绝自动写入", rate),
		)
	}
	return nil
}

func normalizeHallConcretePlatform(raw string) (string, error) {
	p := strings.ToLower(strings.TrimSpace(raw))
	switch p {
	case PlatformOpenAI,
		PlatformAnthropic,
		PlatformGemini,
		PlatformAntigravity,
		PlatformGrok,
		PlatformDeepseek,
		PlatformZhipu,
		PlatformKimi,
		PlatformMiniMax,
		PlatformTypeSafe,
		PlatformOpenCodeGo,
		PlatformCommandCode,
		PlatformCline,
		PlatformOllamaCloud:
		return p, nil
	default:
		return "", infraerrors.BadRequest("UPSTREAM_HALL_UNSUPPORTED_PLATFORM", "暂不支持该上游平台: "+raw)
	}
}

func buildHallGroupModelAllowlist(enabled bool, models []string) GroupModelAllowlist {
	if !enabled || len(models) == 0 {
		return GroupModelAllowlist{Enabled: false}
	}
	normalized, err := normalizeGroupModelAllowlist(GroupModelAllowlist{
		Enabled: true,
		Models:  models,
	})
	if err != nil {
		return GroupModelAllowlist{Enabled: false}
	}
	return normalized
}

func sameHallModelAllowlist(a, b GroupModelAllowlist) bool {
	if a.Enabled != b.Enabled {
		return false
	}
	if !a.Enabled {
		return true
	}
	if len(a.Models) != len(b.Models) {
		return false
	}
	setA := make(map[string]struct{}, len(a.Models))
	for _, m := range a.Models {
		setA[strings.ToLower(strings.TrimSpace(m))] = struct{}{}
	}
	for _, m := range b.Models {
		if _, ok := setA[strings.ToLower(strings.TrimSpace(m))]; !ok {
			return false
		}
	}
	return true
}

func mergeUniquePositiveIDs(existing []int64, add int64) []int64 {
	out := make([]int64, 0, len(existing)+1)
	seen := make(map[int64]struct{}, len(existing)+1)
	for _, id := range existing {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	if add > 0 {
		if _, ok := seen[add]; !ok {
			out = append(out, add)
		}
	}
	return out
}

func mergeUniqueStrings(existing, add []string) []string {
	out := make([]string, 0, len(existing)+len(add))
	seen := make(map[string]struct{}, len(existing)+len(add))
	for _, list := range [][]string{existing, add} {
		for _, item := range list {
			trimmed := strings.TrimSpace(item)
			if trimmed == "" {
				continue
			}
			key := strings.ToLower(trimmed)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, trimmed)
		}
	}
	return out
}

func maskHallSecret(secret string) string {
	s := strings.TrimSpace(secret)
	if s == "" {
		return ""
	}
	if len(s) <= 12 {
		return s[:3] + "****"
	}
	return s[:8] + "..." + s[len(s)-4:]
}

func isValidHallArtifactToken(tok string) bool {
	if len(tok) < 16 || len(tok) > 128 {
		return false
	}
	for i := 0; i < len(tok); i++ {
		c := tok[i]
		isAlphaNum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		if !isAlphaNum && c != '-' && c != '_' {
			return false
		}
	}
	return true
}

func extractHallArtifactToken(rawPath string) string {
	p := strings.TrimSpace(rawPath)
	if p == "" {
		return ""
	}
	const prefix = "/api/v1/public/model-detection-artifacts/"
	const localPrefix = "/api/v1/hall-detections/artifacts/"
	if idx := strings.Index(p, prefix); idx >= 0 {
		p = p[idx+len(prefix):]
	} else if idx := strings.Index(p, localPrefix); idx >= 0 {
		p = p[idx+len(localPrefix):]
	}
	p = strings.Trim(p, "/")
	p = strings.TrimSuffix(p, "/preview")
	p = strings.Trim(p, "/")
	if !isValidHallArtifactToken(p) {
		return ""
	}
	return p
}

func buildLocalHallImage(imgNode gjson.Result, registerToken func(string)) *UpstreamHallDetectionImage {
	if !imgNode.Exists() || !imgNode.IsObject() {
		return nil
	}
	tok := extractHallArtifactToken(imgNode.Get("url").String())
	if tok == "" {
		tok = extractHallArtifactToken(imgNode.Get("preview_url").String())
	}
	status := strings.TrimSpace(imgNode.Get("status").String())
	titleZH := strings.TrimSpace(imgNode.Get("title.zh").String())
	titleEN := strings.TrimSpace(imgNode.Get("title.en").String())
	if tok == "" && status == "" && titleZH == "" && titleEN == "" {
		return nil
	}
	out := &UpstreamHallDetectionImage{
		Status:  status,
		TitleZH: titleZH,
		TitleEN: titleEN,
		Token:   tok,
	}
	if tok != "" {
		if registerToken != nil {
			registerToken(tok)
		}
		out.URL = "/api/v1/hall-detections/artifacts/" + tok
		out.PreviewURL = "/api/v1/hall-detections/artifacts/" + tok + "/preview"
	}
	return out
}

func parseHallStageStatus(node gjson.Result) *UpstreamHallStageStatus {
	if !node.Exists() || !node.IsObject() {
		return nil
	}
	state := strings.TrimSpace(node.Get("state").String())
	model := strings.TrimSpace(node.Get("model").String())
	if state == "" && model == "" {
		return nil
	}
	return &UpstreamHallStageStatus{
		State:           state,
		Model:           model,
		ReasoningEffort: strings.TrimSpace(node.Get("reasoning_effort").String()),
		FinishedAt:      strings.TrimSpace(node.Get("finished_at").String()),
		ReasonCode:      strings.TrimSpace(node.Get("reason_code").String()),
	}
}

func parseHallCardMetrics(parsed gjson.Result, fallbackModels []string, timeRange string) *UpstreamHallCardMetrics {
	code := strings.TrimSpace(parsed.Get("code").String())
	m := &UpstreamHallCardMetrics{
		EffectiveMultiplier: roundHallRate(parsed.Get("effective_multiplier").Float()),
		CombinedGrid:        strings.TrimSpace(parsed.Get("combined_grid").String()),
		SpeedScore:          parsed.Get("ranking_scores.user_speed").Float(),
		ScoreMultiplier:     parsed.Get("ranking_scores.multiplier").Float(),
		ScoreEffectivePrice: parsed.Get("ranking_scores.effective_price").Float(),
		ScoreCacheHit:       parsed.Get("ranking_scores.cache_hit_rate").Float(),
		ScoreSuccess:        parsed.Get("ranking_scores.success_rate").Float(),
		IsImageGroup: parsed.Get("hall_metrics.chart.image").Bool() ||
			parsed.Get("hall_metrics.pricing.image").Bool() ||
			parsed.Get("hall_metrics.probe.image").Bool() ||
			strings.HasPrefix(strings.ToUpper(code), "I"),
	}
	effPrice := parsed.Get("effective_input_price_per_million_1h").Float()
	if effPrice <= 0 {
		effPrice = parsed.Get("effective_input_price_per_million").Float()
	}
	if effPrice > 0 {
		m.EffectivePricePerMillion = math.Round(effPrice*10000) / 10000
	}

	unitPricePerMillion := parsed.Get("model_cards.0.price.input_per_million").Float()
	if unitPricePerMillion <= 0 {
		parsed.Get("model_prices").ForEach(func(_, mp gjson.Result) bool {
			v := mp.Get("input_per_million").Float()
			if v > 0 && (unitPricePerMillion <= 0 || v < unitPricePerMillion) {
				unitPricePerMillion = v
			}
			return true
		})
	}
	if unitPricePerMillion > 0 {
		m.UnitPrice1K = math.Round((unitPricePerMillion/1000.0)*100000) / 100000
	}

	m.Stars = math.Round(parsed.Get("reputation.stars").Float()*100) / 100
	votes := 0
	parsed.Get("reputation.rating_bands").ForEach(func(_, band gjson.Result) bool {
		votes += int(band.Get("votes").Int())
		return true
	})
	m.Votes = votes
	pop := parsed.Get("reputation.popularity_share").Float()
	if pop > 0 {
		m.PopularityShare = math.Round(pop*1000000) / 1000000
	}
	m.IsPopular = pop >= 0.005

	toolTotal, toolPassed := 0, 0
	var passedTools []string
	seenTools := make(map[string]struct{})
	parsed.Get("tool_checks").ForEach(func(_, tc gjson.Result) bool {
		toolTotal++
		tID := strings.TrimSpace(tc.Get("id").String())
		if tc.Get("passed").Bool() || strings.EqualFold(tc.Get("status").String(), "passed") {
			toolPassed++
			if tID != "" {
				if _, exists := seenTools[tID]; !exists {
					seenTools[tID] = struct{}{}
					passedTools = append(passedTools, tID)
				}
			}
		}
		return true
	})
	m.PassedTools = passedTools
	if toolTotal > 0 {
		switch {
		case toolPassed == toolTotal:
			m.ToolStatus = "passed"
		case toolPassed > 0:
			m.ToolStatus = "partial"
		default:
			m.ToolStatus = "failed"
		}
	}

	avgLat := parsed.Get("runtime_trimmed_avg_ttft_ms").Float()
	if avgLat <= 0 {
		avgLat = parsed.Get("avg_ttft_ms").Float()
	}
	if avgLat <= 0 {
		avgLat = parsed.Get("probe_ttft_ms").Float()
	}
	if avgLat > 0 {
		m.AvgLatencyMs = math.Round(avgLat)
	}

	cache1h := 0.0
	if timeRange != "1h" {
		cache1h = parsed.Get("range_cache.cache_hit_rate").Float()
	}
	if cache1h <= 0 {
		cache1h = parsed.Get("runtime_cache_1h.cache_hit_rate").Float()
	}
	if cache1h <= 0 {
		cache1h = parsed.Get("range_cache.cache_hit_rate").Float()
	}
	if cache1h <= 0 {
		rawCache := strings.TrimSuffix(strings.TrimSpace(parsed.Get("cache_hit_rate").String()), "%")
		if rawCache != "" {
			var parsedPct float64
			if _, err := fmt.Sscanf(rawCache, "%f", &parsedPct); err == nil && parsedPct > 0 {
				if parsedPct > 1 {
					cache1h = parsedPct / 100.0
				} else {
					cache1h = parsedPct
				}
			}
		}
	}
	if cache1h > 0 {
		m.CacheHitRate1h = math.Round(cache1h*10000) / 10000
	}

	succ1h := parsed.Get("success_rates." + timeRange).Float()
	if succ1h <= 0 {
		parsed.Get("success_rates").ForEach(func(_, sr gjson.Result) bool {
			if sr.Float() > 0 {
				succ1h = sr.Float()
				return false
			}
			return true
		})
	}
	if succ1h <= 0 {
		succ1h = parsed.Get("probe_success_rate_6h").Float()
		if succ1h > 1 {
			succ1h = succ1h / 100.0
		}
	}
	if succ1h > 0 {
		m.SuccessRate1h = math.Round(succ1h*10000) / 10000
	}

	tps1h := parsed.Get("summary_tps").Float()
	if tps1h <= 0 {
		tps1h = parsed.Get("output_tps").Float()
	}
	if tps1h > 0 {
		m.TPS1h = math.Round(tps1h*10) / 10
	}

	parsed.Get("model_cards").ForEach(func(_, mc gjson.Result) bool {
		modelID := strings.TrimSpace(mc.Get("model").String())
		alias := strings.TrimSpace(mc.Get("alias").String())
		if alias == "" {
			alias = modelID
		}
		if alias == "" {
			return true
		}
		m.ModelChips = append(m.ModelChips, UpstreamHallModelChip{
			Model:  modelID,
			Alias:  alias,
			Health: strings.ToLower(strings.TrimSpace(mc.Get("health").String())),
		})
		return true
	})
	if len(m.ModelChips) == 0 && len(fallbackModels) > 0 {
		for _, fm := range fallbackModels {
			m.ModelChips = append(m.ModelChips, UpstreamHallModelChip{
				Model:  fm,
				Alias:  fm,
				Health: "healthy",
			})
		}
	}

	var pts []float64
	parsed.Get("history").ForEach(func(_, h gjson.Result) bool {
		v := h.Get("avg_ttft_ms").Float()
		if v <= 0 {
			v = h.Get("avg_total_ms").Float()
		}
		if v > 0 {
			pts = append(pts, math.Round(v))
		}
		return true
	})
	if len(pts) > 48 {
		pts = pts[len(pts)-48:]
	}
	m.LatencyPoints = pts
	return m
}

func scaleHallMetricsForLocalSale(m *UpstreamHallCardMetrics, upstreamRate, localSaleRate float64) *UpstreamHallCardMetrics {
	if m == nil {
		return nil
	}
	copied := *m
	copied.ModelChips = slices.Clone(m.ModelChips)
	copied.LatencyPoints = slices.Clone(m.LatencyPoints)
	copied.PassedTools = slices.Clone(m.PassedTools)
	if upstreamRate > 0 && localSaleRate > 0 {
		ratio := localSaleRate / upstreamRate
		if copied.EffectiveMultiplier > 0 {
			copied.EffectiveMultiplier = roundHallRate(copied.EffectiveMultiplier * ratio)
		}
		if copied.EffectivePricePerMillion > 0 {
			copied.EffectivePricePerMillion = math.Round(copied.EffectivePricePerMillion*ratio*10000) / 10000
		}
		if copied.UnitPrice1K > 0 {
			copied.UnitPrice1K = math.Round(copied.UnitPrice1K*ratio*100000) / 100000
		}
	}
	return &copied
}

func parseHallDetectionDetail(md gjson.Result, registerToken func(string)) *UpstreamHallDetectionDetail {
	if !md.Exists() || !md.IsObject() {
		return nil
	}
	status := strings.TrimSpace(md.Get("status").String())
	model := strings.TrimSpace(md.Get("model").String())
	detStage := parseHallStageStatus(md.Get("stages.detection"))
	imgStage := parseHallStageStatus(md.Get("stages.image"))
	txtStage := parseHallStageStatus(md.Get("stages.text"))
	imgPres := buildLocalHallImage(md.Get("presentation.image"), registerToken)

	var txtPres *UpstreamHallDetectionText
	if tn := md.Get("presentation.text"); tn.Exists() && tn.IsObject() {
		q := strings.TrimSpace(tn.Get("question").String())
		a := strings.TrimSpace(tn.Get("answer").String())
		var resPtr *bool
		if r := tn.Get("result"); r.Exists() && (r.Type == gjson.True || r.Type == gjson.False) {
			v := r.Bool()
			resPtr = &v
		}
		if q != "" || a != "" || resPtr != nil {
			txtPres = &UpstreamHallDetectionText{
				Question: q,
				Answer:   a,
				Result:   resPtr,
			}
		}
	}

	if status == "" && detStage == nil && imgStage == nil && txtStage == nil && imgPres == nil && txtPres == nil {
		return nil
	}
	return &UpstreamHallDetectionDetail{
		Status:     status,
		Model:      model,
		UserReason: strings.TrimSpace(md.Get("user_reason").String()),
		DetectedAt: strings.TrimSpace(md.Get("detected_at").String()),
		Detection:  detStage,
		ImageStage: imgStage,
		TextStage:  txtStage,
		Image:      imgPres,
		Text:       txtPres,
	}
}

func (s *UpstreamHallService) allowArtifactToken(tok string) {
	if s == nil || !isValidHallArtifactToken(tok) {
		return
	}
	s.allowedTokens.Store(tok, struct{}{})
}

func (s *UpstreamHallService) registerDetectionTokens(det *UpstreamHallDetectionDetail) {
	if s == nil || det == nil || det.Image == nil {
		return
	}
	if tok := extractHallArtifactToken(det.Image.Token); tok != "" {
		s.allowArtifactToken(tok)
		det.Image.Token = tok
		det.Image.URL = "/api/v1/hall-detections/artifacts/" + tok
		det.Image.PreviewURL = "/api/v1/hall-detections/artifacts/" + tok + "/preview"
	} else if tok := extractHallArtifactToken(det.Image.URL); tok != "" {
		s.allowArtifactToken(tok)
		det.Image.Token = tok
		det.Image.URL = "/api/v1/hall-detections/artifacts/" + tok
		det.Image.PreviewURL = "/api/v1/hall-detections/artifacts/" + tok + "/preview"
	}
}

func (s *UpstreamHallService) ListPublicGroupDetections(
	ctx context.Context,
	allowedGroupIDs map[int64]struct{},
	allowAllPublic bool,
	isAdmin bool,
) (map[int64]UpstreamHallPublicGroupDetection, error) {
	out := make(map[int64]UpstreamHallPublicGroupDetection)
	if s == nil || s.accountRepo == nil || s.adminService == nil {
		return out, nil
	}
	bindings, err := s.ListBindings(ctx)
	if err != nil {
		return nil, err
	}
	if len(bindings) == 0 {
		return out, nil
	}
	groups, err := s.adminService.GetAllGroups(ctx)
	if err != nil {
		return nil, err
	}
	activeGroups := make(map[int64]Group, len(groups))
	for _, g := range groups {
		activeGroups[g.ID] = g
	}

	s.catalogMu.RLock()
	cachedCat := s.catalogCache
	s.catalogMu.RUnlock()
	var liveItemByUpstream map[int64]*UpstreamHallCatalogItem
	if cachedCat != nil {
		liveItemByUpstream = make(map[int64]*UpstreamHallCatalogItem, len(cachedCat.items))
		for i := range cachedCat.items {
			it := &cachedCat.items[i]
			liveItemByUpstream[it.GroupID] = it
		}
	}

	for i := range bindings {
		b := &bindings[i]
		grp, ok := activeGroups[b.LocalGroupID]
		if !ok {
			continue
		}
		if !isAdmin {
			if allowedGroupIDs != nil {
				if _, permitted := allowedGroupIDs[grp.ID]; !permitted {
					continue
				}
			} else if !allowAllPublic || grp.IsExclusive {
				continue
			}
		}
		det := b.Detection
		metrics := b.Metrics
		upstreamRate := b.LastUpstreamRate
		var models []string
		if grp.ModelAllowlist.Enabled && len(grp.ModelAllowlist.Models) > 0 {
			models = slices.Clone(grp.ModelAllowlist.Models)
		}
		if liveItemByUpstream != nil {
			if liveIt, exists := liveItemByUpstream[b.UpstreamGroupID]; exists && liveIt != nil {
				if liveIt.Detection != nil {
					det = liveIt.Detection
				}
				if liveIt.Metrics != nil {
					metrics = liveIt.Metrics
				}
				if liveIt.RateMultiplier > 0 {
					upstreamRate = liveIt.RateMultiplier
				}
				if len(models) == 0 && len(liveIt.Models) > 0 {
					models = slices.Clone(liveIt.Models)
				}
			}
		}
		if det == nil && metrics == nil {
			continue
		}
		var detPtr *UpstreamHallDetectionDetail
		if det != nil {
			detCopy := *det
			if det.Image != nil {
				imgCopy := *det.Image
				detCopy.Image = &imgCopy
			}
			s.registerDetectionTokens(&detCopy)
			detPtr = &detCopy
		}
		localSale := roundHallRate(grp.RateMultiplier)
		scaledMetrics := scaleHallMetricsForLocalSale(metrics, upstreamRate, localSale)
		out[grp.ID] = UpstreamHallPublicGroupDetection{
			GroupID:          grp.ID,
			GroupName:        grp.Name,
			GroupDescription: grp.Description,
			Platform:         grp.Platform,
			RateMultiplier:   localSale,
			Available:        b.LastAvailable && b.Schedulable,
			Models:           models,
			Detection:        detPtr,
			Metrics:          scaledMetrics,
		}
	}
	return out, nil
}

func (s *UpstreamHallService) ResolveBoundUpstreamGroupID(ctx context.Context, localGroupID int64) (int64, error) {
	if localGroupID <= 0 {
		return 0, infraerrors.BadRequest("INVALID_GROUP_ID", "invalid group_id")
	}
	bindings, err := s.ListBindings(ctx)
	if err != nil {
		return 0, err
	}
	for i := range bindings {
		if bindings[i].LocalGroupID == localGroupID && bindings[i].UpstreamGroupID > 0 {
			return bindings[i].UpstreamGroupID, nil
		}
	}
	return 0, infraerrors.NotFound("HALL_GROUP_NOT_BOUND", "该分组未绑定上游检测数据")
}

func (s *UpstreamHallService) FetchProviderImages(ctx context.Context, upstreamGroupID int64) ([]UpstreamHallImageRecord, error) {
	if s == nil || s.accountTestService == nil || s.accountTestService.httpUpstream == nil {
		return nil, infraerrors.ServiceUnavailable("UPSTREAM_HALL_TRANSPORT_UNAVAILABLE", "http upstream transport is unavailable")
	}
	if upstreamGroupID <= 0 {
		return nil, infraerrors.BadRequest("UPSTREAM_HALL_INVALID_GROUP", "invalid upstream group_id")
	}
	cfg, err := s.loadSettings(ctx)
	if err != nil {
		return nil, err
	}
	hallKey := strings.TrimSpace(cfg.HallAPIKey)
	if hallKey == "" {
		return nil, infraerrors.BadRequest("UPSTREAM_HALL_KEY_REQUIRED", "请先配置大厅只读 API 密钥")
	}
	baseURL, err := s.validateBaseURL(cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	cacheKey := fmt.Sprintf("img|%s|%d", hallCatalogCacheKey(baseURL, hallKey, cfg.ProxyID), upstreamGroupID)

	s.mediaMu.RLock()
	cached := s.imagesCache[cacheKey]
	s.mediaMu.RUnlock()
	if cached != nil && time.Since(cached.fetchedAt) < upstreamHallImagesCacheTTL {
		for i := range cached.items {
			if cached.items[i].Image.Token != "" {
				s.allowArtifactToken(cached.items[i].Image.Token)
			}
		}
		return slices.Clone(cached.items), nil
	}

	val, err, _ := s.mediaSF.Do(cacheKey, func() (any, error) {
		reqCtx, cancel := context.WithTimeout(ctx, upstreamHallRequestTimeout)
		defer cancel()
		endpoint := fmt.Sprintf("%s/api/v2/public/providers/%d/images", baseURL, upstreamGroupID)
		req, reqErr := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
		if reqErr != nil {
			return nil, infraerrors.BadRequest("UPSTREAM_HALL_REQUEST_INVALID", reqErr.Error())
		}
		req = req.WithContext(WithHTTPUpstreamRedirectsDisabled(WithHTTPUpstreamProfile(req.Context(), HTTPUpstreamProfileDefault)))
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Authorization", "Bearer "+hallKey)

		proxyURL, proxyErr := s.resolveHallProxyURL(reqCtx, cfg.ProxyID, req)
		if proxyErr != nil {
			return nil, proxyErr
		}
		resp, doErr := s.accountTestService.httpUpstream.Do(req, proxyURL, 0, 0)
		if doErr != nil {
			return nil, infraerrors.New(http.StatusBadGateway, "UPSTREAM_HALL_REQUEST_FAILED", "请求上游检测图片记录失败: "+doErr.Error())
		}
		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, infraerrors.New(http.StatusBadGateway, "UPSTREAM_HALL_HTTP_ERROR", fmt.Sprintf("上游图片记录接口返回 HTTP %d", resp.StatusCode))
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
		if readErr != nil {
			return nil, infraerrors.New(http.StatusBadGateway, "UPSTREAM_HALL_READ_FAILED", "读取上游图片记录失败")
		}

		records := make([]UpstreamHallImageRecord, 0)
		gjson.GetBytes(body, "data.items").ForEach(func(_, node gjson.Result) bool {
			img := buildLocalHallImage(node.Get("presentation.image"), s.allowArtifactToken)
			if img == nil || img.Token == "" {
				return true
			}
			records = append(records, UpstreamHallImageRecord{
				ID:             strings.TrimSpace(node.Get("id").String()),
				PublishedAt:    strings.TrimSpace(node.Get("published_at").String()),
				Verification:   strings.TrimSpace(node.Get("verification").String()),
				CombinedState:  strings.TrimSpace(node.Get("combined.state").String()),
				DetectionState: strings.TrimSpace(node.Get("combined.detection").String()),
				ImageState:     strings.TrimSpace(node.Get("combined.image").String()),
				TextState:      strings.TrimSpace(node.Get("combined.text").String()),
				Image:          *img,
			})
			return true
		})

		s.mediaMu.Lock()
		s.imagesCache[cacheKey] = &cachedHallImages{
			fetchedAt: time.Now().UTC(),
			items:     records,
		}
		s.mediaMu.Unlock()
		return records, nil
	})
	if err != nil {
		return nil, err
	}
	return slices.Clone(val.([]UpstreamHallImageRecord)), nil
}

func (s *UpstreamHallService) FetchArtifact(ctx context.Context, token string, preview bool, allowUnregisteredForAdmin bool) ([]byte, string, error) {
	if s == nil || s.accountTestService == nil || s.accountTestService.httpUpstream == nil {
		return nil, "", infraerrors.ServiceUnavailable("UPSTREAM_HALL_TRANSPORT_UNAVAILABLE", "http upstream transport is unavailable")
	}
	token = strings.TrimSpace(token)
	if !isValidHallArtifactToken(token) {
		return nil, "", infraerrors.BadRequest("INVALID_ARTIFACT_TOKEN", "invalid artifact token")
	}
	if !allowUnregisteredForAdmin {
		if _, ok := s.allowedTokens.Load(token); !ok {
			// Lazy warm registered tokens from DB bindings once if server just restarted.
			_, _ = s.ListPublicGroupDetections(ctx, nil, true, true)
			if _, okAfter := s.allowedTokens.Load(token); !okAfter {
				return nil, "", infraerrors.NotFound("ARTIFACT_NOT_FOUND", "artifact not found")
			}
		}
	}

	kind := "full"
	if preview {
		kind = "preview"
	}
	artKey := kind + "|" + token

	s.mediaMu.RLock()
	cached := s.artifactCache[artKey]
	s.mediaMu.RUnlock()
	if cached != nil && time.Since(cached.fetchedAt) < upstreamHallArtifactCacheTTL {
		return cached.data, cached.contentType, nil
	}

	val, err, _ := s.mediaSF.Do("art|"+artKey, func() (any, error) {
		s.mediaMu.RLock()
		again := s.artifactCache[artKey]
		s.mediaMu.RUnlock()
		if again != nil && time.Since(again.fetchedAt) < upstreamHallArtifactCacheTTL {
			return again, nil
		}

		cfg, cfgErr := s.loadSettings(ctx)
		if cfgErr != nil {
			return nil, cfgErr
		}
		hallKey := strings.TrimSpace(cfg.HallAPIKey)
		if hallKey == "" {
			return nil, infraerrors.NotFound("ARTIFACT_NOT_AVAILABLE", "hall key not configured")
		}
		baseURL, urlErr := s.validateBaseURL(cfg.BaseURL)
		if urlErr != nil {
			return nil, urlErr
		}

		reqCtx, cancel := context.WithTimeout(ctx, upstreamHallRequestTimeout)
		defer cancel()
		endpoint := baseURL + "/api/v1/public/model-detection-artifacts/" + token
		if preview {
			endpoint += "/preview"
		}
		req, reqErr := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
		if reqErr != nil {
			return nil, infraerrors.BadRequest("UPSTREAM_HALL_REQUEST_INVALID", reqErr.Error())
		}
		req = req.WithContext(WithHTTPUpstreamRedirectsDisabled(WithHTTPUpstreamProfile(req.Context(), HTTPUpstreamProfileDefault)))
		req.Header.Set("Authorization", "Bearer "+hallKey)

		proxyURL, proxyErr := s.resolveHallProxyURL(reqCtx, cfg.ProxyID, req)
		if proxyErr != nil {
			return nil, proxyErr
		}
		resp, doErr := s.accountTestService.httpUpstream.Do(req, proxyURL, 0, 0)
		if doErr != nil {
			return nil, infraerrors.New(http.StatusBadGateway, "UPSTREAM_HALL_ARTIFACT_FAILED", "拉取检测图片失败")
		}
		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode == http.StatusNotFound {
			return nil, infraerrors.NotFound("ARTIFACT_NOT_FOUND", "artifact not found")
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, infraerrors.New(http.StatusBadGateway, "UPSTREAM_HALL_ARTIFACT_HTTP_ERROR", fmt.Sprintf("上游图片返回 HTTP %d", resp.StatusCode))
		}

		data, readErr := io.ReadAll(io.LimitReader(resp.Body, upstreamHallMaxArtifactBytes+1))
		if readErr != nil || len(data) > upstreamHallMaxArtifactBytes || len(data) == 0 {
			return nil, infraerrors.New(http.StatusBadGateway, "UPSTREAM_HALL_ARTIFACT_READ_FAILED", "读取检测图片失败")
		}
		ct := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Type")))
		if semi := strings.IndexByte(ct, ';'); semi >= 0 {
			ct = strings.TrimSpace(ct[:semi])
		}
		if !strings.HasPrefix(ct, "image/") {
			ct = http.DetectContentType(data)
			if !strings.HasPrefix(ct, "image/") {
				return nil, infraerrors.New(http.StatusBadGateway, "UPSTREAM_HALL_ARTIFACT_INVALID_TYPE", "非法的图片响应类型")
			}
		}

		entry := &cachedHallArtifact{
			data:        data,
			contentType: ct,
			fetchedAt:   time.Now().UTC(),
		}
		s.mediaMu.Lock()
		if _, exists := s.artifactCache[artKey]; !exists {
			for len(s.artifactOrder) >= upstreamHallMaxCachedArtifacts {
				evictKey := s.artifactOrder[0]
				s.artifactOrder = s.artifactOrder[1:]
				delete(s.artifactCache, evictKey)
			}
			s.artifactOrder = append(s.artifactOrder, artKey)
		}
		s.artifactCache[artKey] = entry
		s.mediaMu.Unlock()
		return entry, nil
	})
	if err != nil {
		return nil, "", err
	}
	art := val.(*cachedHallArtifact)
	return art.data, art.contentType, nil
}
