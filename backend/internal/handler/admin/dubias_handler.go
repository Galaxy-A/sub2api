package admin

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	lmfpd "github.com/Ikaleio/dubias/sdk/go"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type DubiasHandler struct{ svc *service.DubiasService }

func NewDubiasHandler(svc *service.DubiasService) *DubiasHandler { return &DubiasHandler{svc: svc} }

func (h *DubiasHandler) ProbeProxy(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"service": "dubias-api-proxy", "formats": []string{"openai", "responses", "anthropic", "gemini"}, "list_models": true})
}

func (h *DubiasHandler) Proxy(c *gin.Context) {
	var req service.DubiasProxyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid proxy request"})
		return
	}
	var key string
	if req.AccountID == nil && req.MonitorID == nil {
		// Authorization is the panel session under JWT auth. Never forward that
		// credential; the Worker Bearer contract is available under x-api-key auth.
		if c.GetString("auth_method") == "jwt" {
			key = strings.TrimSpace(c.GetHeader("X-Dubias-Upstream-Key"))
		} else if scheme, value, ok := strings.Cut(c.GetHeader("Authorization"), " "); ok && strings.EqualFold(scheme, "Bearer") {
			key = strings.TrimSpace(value)
		}
		if key == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing upstream API key"})
			return
		}
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 180*time.Second)
	defer cancel()
	resp, hash, err := h.svc.Proxy(ctx, req, key)
	if err != nil {
		code, status := infraerrors.ToHTTP(err)
		c.JSON(code, gin.H{"error": status.Message})
		return
	}
	defer func() { _ = resp.Body.Close() }()
	if hash != "" {
		c.Header("X-Dubias-Api-Host-Hash", hash)
	}
	c.Header("Content-Type", resp.Header.Get("Content-Type"))
	c.Header("Cache-Control", "no-store")
	c.Header("X-Accel-Buffering", "no")
	c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
	c.Status(resp.StatusCode)
	c.Writer.WriteHeaderNow()
	buf := make([]byte, 4096)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := c.Writer.Write(buf[:n]); err != nil {
				return
			}
			c.Writer.Flush()
		}
		if readErr != nil {
			return
		}
	}
}

func dubiasResult(c *gin.Context, data any, err error) {
	if !response.ErrorFrom(c, err) {
		response.Success(c, data)
	}
}

func bindDubias(c *gin.Context, input any) bool {
	if err := c.ShouldBindJSON(input); err != nil {
		response.ErrorFrom(c, infraerrors.BadRequest("DUBIAS_INVALID_INPUT", err.Error()))
		return false
	}
	return true
}

func (h *DubiasHandler) BankInfo(c *gin.Context) {
	info, err := h.svc.GetBankInfo(c.Request.Context(), c.Query("refresh") == "true")
	dubiasResult(c, info, err)
}

func (h *DubiasHandler) Challenges(c *gin.Context) {
	count, err := strconv.Atoi(c.DefaultQuery("count", "3"))
	if err != nil || count < 1 || count > 3 {
		response.ErrorFrom(c, infraerrors.BadRequest("DUBIAS_COUNT", "count must be 1 to 3"))
		return
	}
	challenges, err := lmfpd.GenerateChallenges(count)
	dubiasResult(c, gin.H{"challenges": challenges}, err)
}

func (h *DubiasHandler) TokenizerBank(c *gin.Context) {
	bank, err := h.svc.GetTokenizerBank(c.Request.Context())
	dubiasResult(c, bank, err)
}

func (h *DubiasHandler) Analyze(c *gin.Context) {
	var req struct {
		RequestedModel string         `json:"requested_model" binding:"max=200"`
		Outputs        []lmfpd.Output `json:"outputs" binding:"required,min=1,max=3"`
		Strict         bool           `json:"strict"`
	}
	if !bindDubias(c, &req) {
		return
	}
	result, err := h.svc.AnalyzeOutputs(c.Request.Context(), req.RequestedModel, req.Outputs, req.Strict)
	dubiasResult(c, result, err)
}

func (h *DubiasHandler) SaveRecord(c *gin.Context) {
	var req service.DubiasRecordInput
	if !bindDubias(c, &req) {
		return
	}
	state, err := h.svc.SaveRecord(c.Request.Context(), req)
	dubiasResult(c, state, err)
}

func (h *DubiasHandler) Record(c *gin.Context) {
	kind := c.Param("target_type")
	id, err := strconv.ParseInt(c.Param("target_id"), 10, 64)
	if err != nil || id <= 0 || (kind != service.DubiasTargetAccount && kind != service.DubiasTargetChannelMonitor) {
		response.ErrorFrom(c, infraerrors.BadRequest("DUBIAS_TARGET", "invalid fingerprint target"))
		return
	}
	state, err := h.svc.GetRecord(c.Request.Context(), kind, id)
	dubiasResult(c, state, err)
}

func (h *DubiasHandler) BatchRecords(c *gin.Context) {
	var req struct {
		TargetType string  `json:"target_type" binding:"required,oneof=account channel_monitor"`
		TargetIDs  []int64 `json:"target_ids" binding:"required,max=1000,dive,gt=0"`
	}
	if !bindDubias(c, &req) {
		return
	}
	summaries, err := h.svc.BatchSummaries(c.Request.Context(), req.TargetType, req.TargetIDs)
	dubiasResult(c, gin.H{"items": summaries}, err)
}

func (h *DubiasHandler) Alerts(c *gin.Context) {
	alerts, err := h.svc.ListAlerts(c.Request.Context())
	dubiasResult(c, gin.H{"items": alerts}, err)
}

func parseDubiasAccountID(c *gin.Context, param string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(param), 10, 64)
	if err != nil || id <= 0 {
		response.ErrorFrom(c, infraerrors.BadRequest("INVALID_ACCOUNT_ID", "invalid account id"))
		return 0, false
	}
	return id, true
}

func (h *DubiasHandler) Ack(c *gin.Context) {
	id, ok := parseDubiasAccountID(c, "account_id")
	if !ok {
		return
	}
	dubiasResult(c, nil, h.svc.AcknowledgeAlert(c.Request.Context(), id))
}

func (h *DubiasHandler) ConfigureAccount(c *gin.Context) {
	id, ok := parseDubiasAccountID(c, "id")
	if !ok {
		return
	}
	var req service.DubiasAccountConfigInput
	if !bindDubias(c, &req) {
		return
	}
	state, err := h.svc.SaveAccountConfig(c.Request.Context(), id, req)
	dubiasResult(c, state, err)
}

func (h *DubiasHandler) BatchConfigureAccounts(c *gin.Context) {
	var req service.DubiasBatchAccountConfigInput
	if !bindDubias(c, &req) {
		return
	}
	items, err := h.svc.BatchSaveAccountConfig(c.Request.Context(), req)
	dubiasResult(c, gin.H{"items": items}, err)
}

func (h *DubiasHandler) RunAccount(c *gin.Context) {
	id, ok := parseDubiasAccountID(c, "id")
	if !ok {
		return
	}
	var req service.DubiasRunAccountInput
	if c.Request.Body != nil {
		if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
			response.ErrorFrom(c, infraerrors.BadRequest("DUBIAS_INVALID_INPUT", err.Error()))
			return
		}
	}
	state, err := h.svc.RunAccountFingerprintCheck(c.Request.Context(), id, req.Model, req.Format)
	dubiasResult(c, state, err)
}

func (h *DubiasHandler) BatchRunAccounts(c *gin.Context) {
	var req service.DubiasBatchRunAccountsInput
	if !bindDubias(c, &req) {
		return
	}
	results := h.svc.BatchRunAccountFingerprintChecks(c.Request.Context(), req)
	dubiasResult(c, gin.H{"results": results}, nil)
}
