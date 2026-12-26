package admin

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type UpstreamHallHandler struct {
	service        *service.UpstreamHallService
	apiKeyService  *service.APIKeyService
	settingService *service.SettingService
}

func NewUpstreamHallHandler(
	service *service.UpstreamHallService,
	apiKeyService *service.APIKeyService,
	settingService *service.SettingService,
) *UpstreamHallHandler {
	return &UpstreamHallHandler{
		service:        service,
		apiKeyService:  apiKeyService,
		settingService: settingService,
	}
}

// GetSettings 获取上游大厅同步全局设置
// GET /api/v1/admin/upstream-hall/settings
func (h *UpstreamHallHandler) GetSettings(c *gin.Context) {
	settings, err := h.service.GetSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, settings)
}

// UpdateSettings 更新上游大厅同步全局设置
// PUT /api/v1/admin/upstream-hall/settings
func (h *UpstreamHallHandler) UpdateSettings(c *gin.Context) {
	var req service.UpdateUpstreamHallSettingsInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	settings, err := h.service.UpdateSettings(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, settings)
}

// GetCatalog 拉取上游大厅供应商分组目录
// GET /api/v1/admin/upstream-hall/catalog?range=1h&refresh=true
func (h *UpstreamHallHandler) GetCatalog(c *gin.Context) {
	forceRefresh := strings.EqualFold(strings.TrimSpace(c.Query("refresh")), "true") || c.Query("refresh") == "1"
	timeRange := strings.TrimSpace(c.Query("range"))
	catalog, err := h.service.FetchCatalog(c.Request.Context(), timeRange, forceRefresh)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, catalog)
}

// GetProviderImages 获取指定上游分组的历史检测与生图列表（管理端）
// GET /api/v1/admin/upstream-hall/providers/:group_id/images
func (h *UpstreamHallHandler) GetProviderImages(c *gin.Context) {
	groupID, err := strconv.ParseInt(c.Param("group_id"), 10, 64)
	if err != nil || groupID <= 0 {
		response.BadRequest(c, "Invalid group_id")
		return
	}
	items, err := h.service.FetchProviderImages(c.Request.Context(), groupID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

// ListBindings 获取本地已绑定的大厅选品列表
// GET /api/v1/admin/upstream-hall/bindings
func (h *UpstreamHallHandler) ListBindings(c *gin.Context) {
	bindings, err := h.service.ListBindings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, bindings)
}

// UpsertBinding 一键选品上架 / 更新账号与销售分组利润绑定
// POST /api/v1/admin/upstream-hall/bindings
func (h *UpstreamHallHandler) UpsertBinding(c *gin.Context) {
	var req service.UpsertUpstreamHallBindingInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	view, err := h.service.UpsertBinding(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, view)
}

// RemoveBinding 解除账号的大厅自动同步绑定（保留本地账号与分组）
// DELETE /api/v1/admin/upstream-hall/bindings/:account_id
func (h *UpstreamHallHandler) RemoveBinding(c *gin.Context) {
	accountID, err := strconv.ParseInt(c.Param("account_id"), 10, 64)
	if err != nil || accountID <= 0 {
		response.BadRequest(c, "Invalid account_id")
		return
	}
	if err := h.service.RemoveBinding(c.Request.Context(), accountID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"unlinked": true})
}

// SyncNow 立即触发一次上游大厅倍率与在线状态同步
// POST /api/v1/admin/upstream-hall/sync
func (h *UpstreamHallHandler) SyncNow(c *gin.Context) {
	result, err := h.service.SyncNow(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *UpstreamHallHandler) resolveCallerGroupAccess(c *gin.Context) (allowed map[int64]struct{}, allowAllPublic bool, isAdmin bool, err error) {
	if role, ok := middleware.GetUserRoleFromContext(c); ok && role == service.RoleAdmin {
		return nil, true, true, nil
	}
	if subject, ok := middleware.GetAuthSubjectFromContext(c); ok && subject.UserID > 0 && h.apiKeyService != nil {
		groups, grpErr := h.apiKeyService.GetAvailableGroups(c.Request.Context(), subject.UserID)
		if grpErr != nil {
			return nil, false, false, grpErr
		}
		allowed = make(map[int64]struct{}, len(groups))
		for i := range groups {
			allowed[groups[i].ID] = struct{}{}
		}
		return allowed, false, false, nil
	}
	if h.settingService != nil {
		rt := h.settingService.GetModelPlazaRuntime(c.Request.Context())
		if rt.Enabled && !rt.RequireAuth {
			return nil, true, false, nil
		}
	}
	return map[int64]struct{}{}, false, false, nil
}

// ListPublicGroupDetections 获取当前访客可见的本地已上架分组真机检测结果（脱敏）
// GET /api/v1/hall-detections/groups
func (h *UpstreamHallHandler) ListPublicGroupDetections(c *gin.Context) {
	allowed, allowAllPublic, isAdmin, err := h.resolveCallerGroupAccess(c)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	items, err := h.service.ListPublicGroupDetections(c.Request.Context(), allowed, allowAllPublic, isAdmin)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

// GetPublicGroupImages 获取本地已上架分组的历史真机生图记录（脱敏）
// GET /api/v1/hall-detections/groups/:group_id/images
func (h *UpstreamHallHandler) GetPublicGroupImages(c *gin.Context) {
	localGroupID, err := strconv.ParseInt(c.Param("group_id"), 10, 64)
	if err != nil || localGroupID <= 0 {
		response.BadRequest(c, "Invalid group_id")
		return
	}
	allowed, allowAllPublic, isAdmin, err := h.resolveCallerGroupAccess(c)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	visible, err := h.service.ListPublicGroupDetections(c.Request.Context(), allowed, allowAllPublic, isAdmin)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if !isAdmin {
		if _, ok := visible[localGroupID]; !ok {
			response.NotFound(c, "Group detection not found")
			return
		}
	}
	upstreamGroupID, err := h.service.ResolveBoundUpstreamGroupID(c.Request.Context(), localGroupID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	items, err := h.service.FetchProviderImages(c.Request.Context(), upstreamGroupID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

// GetArtifact 代理输出真机检测原图（后端自动携带大厅密钥并内存缓存）
// GET /api/v1/hall-detections/artifacts/:token
func (h *UpstreamHallHandler) GetArtifact(c *gin.Context) {
	h.serveArtifact(c, false)
}

// GetArtifactPreview 代理输出真机检测缩略图（后端自动携带大厅密钥并内存缓存）
// GET /api/v1/hall-detections/artifacts/:token/preview
func (h *UpstreamHallHandler) GetArtifactPreview(c *gin.Context) {
	h.serveArtifact(c, true)
}

func (h *UpstreamHallHandler) serveArtifact(c *gin.Context, preview bool) {
	role, _ := middleware.GetUserRoleFromContext(c)
	isAdmin := role == service.RoleAdmin
	data, contentType, err := h.service.FetchArtifact(c.Request.Context(), c.Param("token"), preview, isAdmin)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "public, max-age=3600")
	c.Data(http.StatusOK, contentType, data)
}
