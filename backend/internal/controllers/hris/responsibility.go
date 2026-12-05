package hris

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nuhptr/karyaflow/backend/internal/controllers/shared"
	"github.com/nuhptr/karyaflow/backend/internal/models"
	hrissvc "github.com/nuhptr/karyaflow/backend/internal/services/hris"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

/**
 * ResponsibilityController handles HTTP requests for role responsibilities.
 */
type ResponsibilityController struct {
	service *hrissvc.ResponsibilityService
}

/**
 * NewResponsibilityController constructs a ResponsibilityController.
 */
func NewResponsibilityController(service *hrissvc.ResponsibilityService) *ResponsibilityController {
	return &ResponsibilityController{service: service}
}

/**
 * List handles GET /api/v1/responsibilities?role_id=... to list role duties.
 */
func (ctrl *ResponsibilityController) List(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	roleID, validRole := shared.ParseQueryID(ginCtx, "role_id")
	if !validRole {
		views.Error(ginCtx, http.StatusBadRequest, "valid role_id query param is required")
		return
	}
	items, err := ctrl.service.List(userID, roleID)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, items)
}

/**
 * Create handles POST /api/v1/responsibilities to add a duty to an owned role.
 */
func (ctrl *ResponsibilityController) Create(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	var req models.ResponsibilityRequest
	if err := shared.DecodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	item, err := ctrl.service.Create(userID, req)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.Created(ginCtx, item)
}

/**
 * Delete handles DELETE /api/v1/responsibilities/:id to remove a role duty.
 */
func (ctrl *ResponsibilityController) Delete(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	respID, validID := shared.ParsePathID(ginCtx, "id")
	if !validID {
		views.Error(ginCtx, http.StatusBadRequest, "invalid responsibility id")
		return
	}
	if err := ctrl.service.Delete(userID, respID); err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.Message(ginCtx, http.StatusOK, "responsibility deleted")
}
