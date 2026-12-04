package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/services"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

/**
 * EmployeeController handles HTTP CRUD requests for company employees.
 */
type EmployeeController struct {
	service *services.EmployeeService
}

/**
 * NewEmployeeController constructs an EmployeeController backed by EmployeeService.
 */
func NewEmployeeController(service *services.EmployeeService) *EmployeeController {
	return &EmployeeController{service: service}
}

/**
 * List handles GET /api/v1/employees with company, team, role, and search filters.
 */
func (ctrl *EmployeeController) List(ginCtx *gin.Context) {
	userID, valid := requireUserID(ginCtx)
	if !valid {
		return
	}
	companyID, validComp := parseQueryID(ginCtx, "company_id")
	if !validComp {
		views.Error(ginCtx, http.StatusBadRequest, "valid company_id query param is required")
		return
	}
	teamID, _ := parseQueryID(ginCtx, "team_id")
	roleID, _ := parseQueryID(ginCtx, "role_id")
	search := ginCtx.Query("search")

	employees, err := ctrl.service.List(userID, companyID, teamID, roleID, search)
	if err != nil {
		handleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, employees)
}

/**
 * Create handles POST /api/v1/employees to add an employee to an owned company.
 */
func (ctrl *EmployeeController) Create(ginCtx *gin.Context) {
	userID, valid := requireUserID(ginCtx)
	if !valid {
		return
	}
	var req models.EmployeeRequest
	if err := decodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	employee, err := ctrl.service.Create(userID, req)
	if err != nil {
		handleServiceError(ginCtx, err)
		return
	}
	views.Created(ginCtx, employee)
}

/**
 * Update handles PUT /api/v1/employees/:id to modify an owned employee record.
 */
func (ctrl *EmployeeController) Update(ginCtx *gin.Context) {
	userID, valid := requireUserID(ginCtx)
	if !valid {
		return
	}
	empID, validID := parsePathID(ginCtx, "id")
	if !validID {
		views.Error(ginCtx, http.StatusBadRequest, "invalid employee id")
		return
	}
	var req models.EmployeeRequest
	if err := decodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	employee, err := ctrl.service.Update(userID, empID, req)
	if err != nil {
		handleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, employee)
}

/**
 * Delete handles DELETE /api/v1/employees/:id to remove an owned employee record.
 */
func (ctrl *EmployeeController) Delete(ginCtx *gin.Context) {
	userID, valid := requireUserID(ginCtx)
	if !valid {
		return
	}
	empID, validID := parsePathID(ginCtx, "id")
	if !validID {
		views.Error(ginCtx, http.StatusBadRequest, "invalid employee id")
		return
	}
	if err := ctrl.service.Delete(userID, empID); err != nil {
		handleServiceError(ginCtx, err)
		return
	}
	views.Message(ginCtx, http.StatusOK, "employee deleted")
}
