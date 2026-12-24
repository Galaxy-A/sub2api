package admin

import (
	"encoding/json"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// OpenAIIdentityProfileHandler 处理 OpenAI 身份伪装模板的 HTTP 请求
type OpenAIIdentityProfileHandler struct {
	service *service.OpenAIIdentityProfileService
}

// NewOpenAIIdentityProfileHandler 创建身份模板处理器
func NewOpenAIIdentityProfileHandler(service *service.OpenAIIdentityProfileService) *OpenAIIdentityProfileHandler {
	return &OpenAIIdentityProfileHandler{service: service}
}

// CreateOpenAIIdentityProfileRequest 创建模板请求
type CreateOpenAIIdentityProfileRequest struct {
	Name              string          `json:"name" binding:"required"`
	Scope             string          `json:"scope" binding:"required"`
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
}

// UpdateOpenAIIdentityProfileRequest 更新模板请求（部分更新）
type UpdateOpenAIIdentityProfileRequest struct {
	Name              *string          `json:"name"`
	Scope             *string          `json:"scope"`
	IdentityMode      *string          `json:"identity_mode"`
	Originator        *string          `json:"originator"`
	ClientVersion     *string          `json:"client_version"`
	UASuffix          *string          `json:"ua_suffix"`
	UATrailer         *string          `json:"ua_trailer"`
	VersionSource     *string          `json:"version_source"`
	DeviceID          *string          `json:"device_id"`
	FingerprintMode   *string          `json:"fingerprint_mode"`
	IdentityNamespace *string          `json:"identity_namespace"`
	TLSProfileID      *int64           `json:"tls_profile_id"`
	Description       *string          `json:"description"`
	ExtraJSON         *json.RawMessage `json:"extra_json"`
}

// List 获取所有模板
// GET /api/v1/admin/openai-identity-profiles
func (h *OpenAIIdentityProfileHandler) List(c *gin.Context) {
	profiles, err := h.service.List(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, profiles)
}

// GetByID 根据 ID 获取模板
// GET /api/v1/admin/openai-identity-profiles/:id
func (h *OpenAIIdentityProfileHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid profile ID")
		return
	}

	profile, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if profile == nil {
		response.NotFound(c, "Profile not found")
		return
	}

	response.Success(c, profile)
}

// Create 创建模板
// POST /api/v1/admin/openai-identity-profiles
func (h *OpenAIIdentityProfileHandler) Create(c *gin.Context) {
	var req CreateOpenAIIdentityProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	profile := &model.OpenAIIdentityProfile{
		Name:              req.Name,
		Scope:             req.Scope,
		IdentityMode:      req.IdentityMode,
		Originator:        req.Originator,
		ClientVersion:     req.ClientVersion,
		UASuffix:          req.UASuffix,
		UATrailer:         req.UATrailer,
		VersionSource:     req.VersionSource,
		DeviceID:          req.DeviceID,
		FingerprintMode:   req.FingerprintMode,
		IdentityNamespace: req.IdentityNamespace,
		TLSProfileID:      req.TLSProfileID,
		Description:       req.Description,
		ExtraJSON:         req.ExtraJSON,
	}

	created, err := h.service.Create(c.Request.Context(), profile)
	if err != nil {
		if _, ok := err.(*model.ValidationError); ok {
			response.BadRequest(c, err.Error())
			return
		}
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, created)
}

// Update 更新模板（支持部分更新）
// PUT /api/v1/admin/openai-identity-profiles/:id
func (h *OpenAIIdentityProfileHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid profile ID")
		return
	}

	var req UpdateOpenAIIdentityProfileRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	existing, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if existing == nil {
		response.NotFound(c, "Profile not found")
		return
	}

	profile := &model.OpenAIIdentityProfile{
		ID:                id,
		Name:              existing.Name,
		Scope:             existing.Scope,
		IdentityMode:      existing.IdentityMode,
		Originator:        existing.Originator,
		ClientVersion:     existing.ClientVersion,
		UASuffix:          existing.UASuffix,
		UATrailer:         existing.UATrailer,
		VersionSource:     existing.VersionSource,
		DeviceID:          existing.DeviceID,
		FingerprintMode:   existing.FingerprintMode,
		IdentityNamespace: existing.IdentityNamespace,
		TLSProfileID:      existing.TLSProfileID,
		Description:       existing.Description,
		ExtraJSON:         existing.ExtraJSON,
	}

	if req.Name != nil {
		profile.Name = *req.Name
	}
	if req.Scope != nil {
		profile.Scope = *req.Scope
	}
	if req.IdentityMode != nil {
		profile.IdentityMode = *req.IdentityMode
	}
	if req.Originator != nil {
		profile.Originator = *req.Originator
	}
	if req.ClientVersion != nil {
		profile.ClientVersion = *req.ClientVersion
	}
	if req.UASuffix != nil {
		profile.UASuffix = *req.UASuffix
	}
	if req.UATrailer != nil {
		profile.UATrailer = *req.UATrailer
	}
	if req.VersionSource != nil {
		profile.VersionSource = *req.VersionSource
	}
	if req.DeviceID != nil {
		profile.DeviceID = *req.DeviceID
	}
	if req.FingerprintMode != nil {
		profile.FingerprintMode = *req.FingerprintMode
	}
	if req.IdentityNamespace != nil {
		profile.IdentityNamespace = *req.IdentityNamespace
	}
	if req.TLSProfileID != nil {
		profile.TLSProfileID = req.TLSProfileID
	}
	// TLS 解绑：ShouldBindJSON 无法区分「未提供」与显式 null（*int64 都保持 nil）。
	// 重读缓存 body 检测键存在性，显式 null 才清空绑定。
	if raw, ok := updateTLSProfileIDRaw(c); ok {
		if raw == nil {
			profile.TLSProfileID = nil
		} else {
			var tlsProfileID *int64
			if err := json.Unmarshal(raw, &tlsProfileID); err != nil {
				response.BadRequest(c, "Invalid tls_profile_id: "+err.Error())
				return
			}
			profile.TLSProfileID = tlsProfileID
		}
	}
	if req.Description != nil {
		profile.Description = *req.Description
	}
	if req.ExtraJSON != nil {
		profile.ExtraJSON = *req.ExtraJSON
	}

	updated, err := h.service.Update(c.Request.Context(), profile)
	if err != nil {
		if _, ok := err.(*model.ValidationError); ok {
			response.BadRequest(c, err.Error())
			return
		}
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, updated)
}

// updateTLSProfileIDRaw 从缓存 body 检测 tls_profile_id 键是否存在并返回原始值。
// 返回 ok=false 表示键未提供（保持现有值），ok=true 且 raw=nil 表示显式 null（解绑）。
func updateTLSProfileIDRaw(c *gin.Context) (raw json.RawMessage, ok bool) {
	var envelope map[string]json.RawMessage
	if err := c.ShouldBindBodyWith(&envelope, binding.JSON); err != nil {
		return nil, false
	}
	raw, ok = envelope["tls_profile_id"]
	return raw, ok
}

// Delete 删除模板
// DELETE /api/v1/admin/openai-identity-profiles/:id
func (h *OpenAIIdentityProfileHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid profile ID")
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, gin.H{"message": "Profile deleted successfully"})
}

// SetDefault 设为全局默认模板
// PUT /api/v1/admin/openai-identity-profiles/:id/default
func (h *OpenAIIdentityProfileHandler) SetDefault(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid profile ID")
		return
	}

	if err := h.service.SetDefault(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, gin.H{"message": "Default profile set successfully"})
}
