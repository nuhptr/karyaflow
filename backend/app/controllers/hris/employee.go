package hris

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/nuhptr/karyaflow/backend/app/controllers/shared"
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/responses"
	hrisservice "github.com/nuhptr/karyaflow/backend/app/services/hris"
)

/** EmployeeController handles HTTP CRUD requests for company employees. */
type EmployeeController struct {
	service *hrisservice.EmployeeService
}

/** NewEmployeeController constructs an EmployeeController backed by EmployeeService. */
func NewEmployeeController(service *hrisservice.EmployeeService) *EmployeeController {
	return &EmployeeController{service: service}
}

/** List handles GET /api/v1/employees with company, team, role, and search filters. */
func (controller *EmployeeController) List(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	companyID, validCompany := shared.ParseQueryID(fiberContext, "company_id")
	if !validCompany {
		return responses.Error(fiberContext, http.StatusBadRequest, "valid company_id query param is required")
	}

	teamID, _ := shared.ParseQueryID(fiberContext, "team_id")
	roleID, _ := shared.ParseQueryID(fiberContext, "role_id")
	search := fiberContext.Query("search")

	employees, serviceError := controller.service.List(userID, models.EmployeeFilter{
		CompanyID: companyID, TeamID: teamID, RoleID: roleID, Search: search,
	})
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.OK(fiberContext, employees)
}

/** Create handles POST /api/v1/employees to add an employee to an owned company. */
func (controller *EmployeeController) Create(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	var requestPayload models.EmployeeRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	employee, serviceError := controller.service.Create(userID, requestPayload)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.Created(fiberContext, employee)
}

/** Update handles PUT /api/v1/employees/:id to modify an owned employee record. */
func (controller *EmployeeController) Update(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	employeeID, validID := shared.ParsePathID(fiberContext, "id")
	if !validID {
		return responses.Error(fiberContext, http.StatusBadRequest, "invalid employee id")
	}

	var requestPayload models.EmployeeRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	employee, serviceError := controller.service.Update(userID, employeeID, requestPayload)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.OK(fiberContext, employee)
}

/** Delete handles DELETE /api/v1/employees/:id to remove an owned employee record. */
func (controller *EmployeeController) Delete(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	employeeID, validID := shared.ParsePathID(fiberContext, "id")
	if !validID {
		return responses.Error(fiberContext, http.StatusBadRequest, "invalid employee id")
	}

	if serviceError := controller.service.Delete(userID, employeeID); serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.Message(fiberContext, http.StatusOK, "employee deleted")
}
