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
 * RoleController handles HTTP CRUD requests for roles under owned companies.
 */
type RoleController struct {
	service *hrissvc.RoleService
}

/**
 * NewRoleController constructs a RoleController backed by RoleService.
 */
func NewRoleController(service *hrissvc.RoleService) *RoleController {
	return &RoleController{service: service}
}

/**
 * List handles GET /api/v1/roles?company_id=... to list roles with duties.
 */
func (ctrl *RoleController) List(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	companyID, validComp := shared.ParseQueryID(ginCtx, "company_id")
	if !validComp {
		views.Error(ginCtx, http.StatusBadRequest, "valid company_id query param is required")
		return
	}
	roles, err := ctrl.service.List(userID, companyID)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, roles)
}

/**
 * Create handles POST /api/v1/roles to add a job role to an owned company.
 */
func (ctrl *RoleController) Create(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	var req models.RoleRequest
	if err := shared.DecodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	role, err := ctrl.service.Create(userID, req)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.Created(ginCtx, role)
}

/**
 * Update handles PUT /api/v1/roles/:id to rename an owned job role.
 */
func (ctrl *RoleController) Update(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	roleID, validID := shared.ParsePathID(ginCtx, "id")
	if !validID {
		views.Error(ginCtx, http.StatusBadRequest, "invalid role id")
		return
	}
	var req models.RoleRequest
	if err := shared.DecodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	role, err := ctrl.service.Update(userID, roleID, req)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, role)
}

/**
 * Delete handles DELETE /api/v1/roles/:id to delete an owned job role.
 */
func (ctrl *RoleController) Delete(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	roleID, validID := shared.ParsePathID(ginCtx, "id")
	if !validID {
		views.Error(ginCtx, http.StatusBadRequest, "invalid role id")
		return
	}
	if err := ctrl.service.Delete(userID, roleID); err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.Message(ginCtx, http.StatusOK, "role deleted")
}
