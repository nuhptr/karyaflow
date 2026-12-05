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
 * CompanyController handles HTTP CRUD requests for user-owned companies.
 */
type CompanyController struct {
	service *hrissvc.CompanyService
}

/**
 * NewCompanyController constructs a CompanyController backed by CompanyService.
 */
func NewCompanyController(service *hrissvc.CompanyService) *CompanyController {
	return &CompanyController{service: service}
}

/**
 * List handles GET /api/v1/companies and returns all companies owned by the caller.
 */
func (ctrl *CompanyController) List(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	views.OK(ginCtx, ctrl.service.List(userID))
}

/**
 * Create handles POST /api/v1/companies to create a new company for the caller.
 */
func (ctrl *CompanyController) Create(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	var req models.CompanyRequest
	if err := shared.DecodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	company, err := ctrl.service.Create(userID, req)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.Created(ginCtx, company)
}

/**
 * Update handles PUT /api/v1/companies/:id to modify an owned company.
 */
func (ctrl *CompanyController) Update(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	companyID, validID := shared.ParsePathID(ginCtx, "id")
	if !validID {
		views.Error(ginCtx, http.StatusBadRequest, "invalid company id")
		return
	}
	var req models.CompanyRequest
	if err := shared.DecodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	company, err := ctrl.service.Update(userID, companyID, req)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, company)
}

/**
 * Delete handles DELETE /api/v1/companies/:id to remove an owned company.
 */
func (ctrl *CompanyController) Delete(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	companyID, validID := shared.ParsePathID(ginCtx, "id")
	if !validID {
		views.Error(ginCtx, http.StatusBadRequest, "invalid company id")
		return
	}
	if err := ctrl.service.Delete(userID, companyID); err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.Message(ginCtx, http.StatusOK, "company deleted")
}
