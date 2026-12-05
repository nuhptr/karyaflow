package hris

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nuhptr/karyaflow/backend/internal/controllers/shared"
	"github.com/nuhptr/karyaflow/backend/internal/models"
	hrissvc "github.com/nuhptr/karyaflow/backend/internal/services/hris"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

/** EmployeeController handles HTTP CRUD requests for company employees. */
type EmployeeController struct {
	service *hrissvc.EmployeeService
}

/** NewEmployeeController constructs an EmployeeController backed by EmployeeService. */
func NewEmployeeController(service *hrissvc.EmployeeService) *EmployeeController {
	return &EmployeeController{service: service}
}

/** List handles GET /api/v1/employees with company, team, role, and search filters. */
func (ctrl *EmployeeController) List(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	companyID, validComp := shared.ParseQueryID(ginCtx, "company_id")
	if !validComp {
		views.Error(ginCtx, http.StatusBadRequest, "valid company_id query param is required")
		return
	}
	teamID, _ := shared.ParseQueryID(ginCtx, "team_id")
	roleID, _ := shared.ParseQueryID(ginCtx, "role_id")
	search := ginCtx.Query("search")

	employees, err := ctrl.service.List(userID, companyID, teamID, roleID, search)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, employees)
}

/** Create handles POST /api/v1/employees to add an employee to an owned company. */
func (ctrl *EmployeeController) Create(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	var req models.EmployeeRequest
	if err := shared.DecodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	employee, err := ctrl.service.Create(userID, req)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.Created(ginCtx, employee)
}

/** Update handles PUT /api/v1/employees/:id to modify an owned employee record. */
func (ctrl *EmployeeController) Update(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	empID, validID := shared.ParsePathID(ginCtx, "id")
	if !validID {
		views.Error(ginCtx, http.StatusBadRequest, "invalid employee id")
		return
	}
	var req models.EmployeeRequest
	if err := shared.DecodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	employee, err := ctrl.service.Update(userID, empID, req)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, employee)
}

/** Delete handles DELETE /api/v1/employees/:id to remove an owned employee record. */
func (ctrl *EmployeeController) Delete(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	empID, validID := shared.ParsePathID(ginCtx, "id")
	if !validID {
		views.Error(ginCtx, http.StatusBadRequest, "invalid employee id")
		return
	}
	if err := ctrl.service.Delete(userID, empID); err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.Message(ginCtx, http.StatusOK, "employee deleted")
}
