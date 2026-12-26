package service

import (
	"context"
	"encoding/json"
	"time"

	lmfpd "github.com/Ikaleio/dubias/sdk/go"
)

const (
	DubiasTargetAccount        = "account"
	DubiasTargetChannelMonitor = "channel_monitor"
	DubiasOutcomeMatch         = "match"
	DubiasOutcomeMismatch      = "mismatch"
	DubiasOutcomeLow           = "low"
	DubiasOutcomeNotModel      = "not_model"
	DubiasOutcomeUnscorable    = "unscorable"
	DubiasOutcomeUnlisted      = "unlisted"
	DubiasOutcomeError         = "error"
)

type DubiasOptions struct {
	Model          string `json:"model,omitempty" binding:"max=200"`
	Format         string `json:"format" binding:"omitempty,oneof=openai responses anthropic gemini"`
	Effort         string `json:"effort" binding:"max=32"`
	ServiceTier    string `json:"service_tier" binding:"oneof=flex default fast ultrafast"`
	Stream         bool   `json:"stream"`
	Parallel       bool   `json:"parallel"`
	Relaxed        bool   `json:"relaxed"`
	AutoVerify     bool   `json:"auto_verify"`
	TokenizerProbe bool   `json:"tokenizer_probe"`
	ImageMode      bool   `json:"image_mode"`
	ShareStats     bool   `json:"share_stats"`
}

func DefaultDubiasOptions() DubiasOptions {
	return DubiasOptions{Format: "responses", ServiceTier: "default", Stream: true, Parallel: true, Relaxed: true, AutoVerify: true, ShareStats: false}
}

// Preserve explicit false values, including the telemetry opt-out, on partial JSON inputs.
func (o *DubiasOptions) UnmarshalJSON(data []byte) error {
	type options DubiasOptions
	v := options(DefaultDubiasOptions())
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*o = DubiasOptions(v)
	return nil
}

type DubiasAccountConfigInput struct {
	Enabled         bool           `json:"enabled"`
	IntervalSeconds int            `json:"interval_seconds" binding:"omitempty,min=60,max=2147483647"`
	Model           string         `json:"model" binding:"max=200"`
	Options         *DubiasOptions `json:"options"`
}

type DubiasBatchAccountConfigInput struct {
	AccountIDs      []int64        `json:"account_ids" binding:"required,min=1,max=1000,dive,gt=0"`
	Enabled         bool           `json:"enabled"`
	IntervalSeconds int            `json:"interval_seconds" binding:"omitempty,min=60,max=2147483647"`
	Model           string         `json:"model" binding:"max=200"`
	Options         *DubiasOptions `json:"options"`
}

type DubiasRunAccountInput struct {
	Model  string `json:"model" binding:"max=200"`
	Format string `json:"format,omitempty" binding:"omitempty,oneof=openai responses anthropic gemini"`
}

type DubiasBatchRunAccountsInput struct {
	AccountIDs []int64 `json:"account_ids" binding:"required,min=1,max=50,dive,gt=0"`
	Model      string  `json:"model" binding:"max=200"`
}

type DubiasBatchRunAccountItem struct {
	AccountID int64                     `json:"account_id"`
	Summary   *DubiasFingerprintSummary `json:"summary,omitempty"`
	Error     string                    `json:"error,omitempty"`
}

type DubiasFingerprintSummary struct {
	TargetType        string        `json:"target_type"`
	TargetID          int64         `json:"target_id"`
	Enabled           bool          `json:"enabled"`
	IntervalSeconds   int           `json:"interval_seconds"`
	Options           DubiasOptions `json:"options"`
	TestedModel       string        `json:"tested_model"`
	TopModel          string        `json:"top_model"`
	TopDisplayName    string        `json:"top_display_name"`
	Outcome           string        `json:"outcome"`
	Probability       *float64      `json:"probability"`
	RankingScore      *float64      `json:"ranking_score"`
	UsedOutputs       int           `json:"used_outputs"`
	DetectorVersion   string        `json:"detector_version"`
	ErrorMessage      string        `json:"error_message"`
	AlertActive       bool          `json:"alert_active"`
	AlertAcknowledged bool          `json:"alert_acknowledged"`
	LastCheckedAt     *time.Time    `json:"last_checked_at"`
}

type DubiasFingerprintState struct {
	DubiasFingerprintSummary
	ID               int64           `json:"id"`
	TokenizerVerdict json.RawMessage `json:"tokenizer_verdict"`
	ResultJSON       json.RawMessage `json:"result_json"`
	LastTelemetryAt  *time.Time      `json:"last_telemetry_at"`
	LastTelemetryKey string          `json:"last_telemetry_key"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

func (s *DubiasFingerprintState) Summary() *DubiasFingerprintSummary {
	if s == nil {
		return nil
	}
	return &s.DubiasFingerprintSummary
}

type DubiasRepository interface {
	GetByTarget(context.Context, string, int64) (*DubiasFingerprintState, error)
	BatchGetByTargets(context.Context, string, []int64) (map[int64]*DubiasFingerprintState, error)
	UpsertConfig(context.Context, string, int64, bool, int, DubiasOptions) (*DubiasFingerprintState, error)
	UpsertCheckResult(context.Context, *DubiasFingerprintState) (*DubiasFingerprintState, error)
	ListDueAccounts(context.Context, time.Time, int) ([]*DubiasFingerprintState, error)
	ListActiveAlerts(context.Context, string) ([]*DubiasFingerprintState, error)
	AcknowledgeAlert(context.Context, string, int64) error
	DeleteByTarget(context.Context, string, int64) error
	MarkTelemetrySent(context.Context, string, int64, string, time.Time) error
}

type DubiasBankModelItem struct {
	ID            string `json:"id"`
	DisplayName   string `json:"display_name"`
	Family        string `json:"family"`
	FamilyName    string `json:"family_name"`
	ResponseCount int    `json:"response_count"`
	AddedAt       string `json:"added_at"`
}

type DubiasBankInfo struct {
	ModelCount      int                   `json:"model_count"`
	Models          []DubiasBankModelItem `json:"models"`
	ReferenceSHA256 string                `json:"reference_sha256"`
	BuiltAt         string                `json:"built_at"`
}

type DubiasProxyRequest struct {
	URL          string            `json:"url"`
	Format       string            `json:"format" binding:"required,oneof=openai responses anthropic gemini"`
	Method       string            `json:"method,omitempty" binding:"omitempty,oneof=POST GET"`
	Body         map[string]any    `json:"body,omitempty"`
	AccountID    *int64            `json:"account_id,omitempty" binding:"omitempty,gt=0,excluded_with=MonitorID"`
	MonitorID    *int64            `json:"monitor_id,omitempty" binding:"omitempty,gt=0"`
	ExtraHeaders map[string]string `json:"extra_headers,omitempty"`
}

type DubiasAnalysis struct {
	Analysis        *lmfpd.Analysis `json:"analysis"`
	Outcome         string          `json:"outcome"`
	DetectorVersion string          `json:"detector_version"`
}

type DubiasRecordInput struct {
	TargetType      string          `json:"target_type" binding:"required_with=TargetID,omitempty,oneof=account channel_monitor"`
	TargetID        int64           `json:"target_id" binding:"required_with=TargetType,omitempty,gt=0"`
	Options         *DubiasOptions  `json:"options"`
	Analysis        *lmfpd.Analysis `json:"analysis"`
	TokenizerReport *struct {
		Verdict json.RawMessage `json:"verdict"`
	} `json:"tokenizer_report"`
	TestedModel      string          `json:"tested_model" binding:"required,max=200"`
	TopModel         string          `json:"top_model" binding:"max=200"`
	TopDisplayName   string          `json:"top_display_name" binding:"max=200"`
	Outcome          string          `json:"outcome" binding:"required,oneof=match mismatch low not_model unscorable unlisted error"`
	Probability      *float64        `json:"probability" binding:"omitempty,gte=0,lte=1"`
	RankingScore     *float64        `json:"ranking_score"`
	UsedOutputs      int             `json:"used_outputs" binding:"min=0,max=3"`
	DetectorVersion  string          `json:"detector_version" binding:"max=128"`
	TokenizerVerdict json.RawMessage `json:"tokenizer_verdict"`
	ResultJSON       json.RawMessage `json:"result_json"`
	ErrorMessage     string          `json:"error_message" binding:"max=2000"`
	APIHostHash      string          `json:"api_host_hash" binding:"omitempty,len=64,hexadecimal,lowercase"`
	ShareStats       bool            `json:"share_stats"`
}

type DubiasAlert struct {
	*DubiasFingerprintSummary
	AccountID   int64  `json:"account_id"`
	AccountName string `json:"account_name"`
	Platform    string `json:"platform"`
	AccountType string `json:"account_type"`
}
