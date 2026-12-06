package hris

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/nuhptr/karyaflow/backend/app/controllers/shared"
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/responses"
	hrisservice "github.com/nuhptr/karyaflow/backend/app/services/hris"
)

/** RoleController handles HTTP CRUD requests for roles under owned companies. */
type RoleController struct {
	service *hrisservice.RoleService
}

/** NewRoleController constructs a RoleController backed by RoleService. */
func NewRoleController(service *hrisservice.RoleService) *RoleController {
	return &RoleController{service: service}
}

/** List handles GET /api/v1/roles?company_id=... to list roles with duties. */
func (controller *RoleController) List(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	companyID, validCompany := shared.ParseQueryID(fiberContext, "company_id")
	if !validCompany {
		return responses.Error(fiberContext, http.StatusBadRequest, "valid company_id query param is required")
	}

	roles, serviceError := controller.service.List(userID, companyID)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.OK(fiberContext, roles)
}

/** Create handles POST /api/v1/roles to add a job role to an owned company. */
func (controller *RoleController) Create(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	var requestPayload models.RoleRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	role, serviceError := controller.service.Create(userID, requestPayload)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.Created(fiberContext, role)
}

/** Update handles PUT /api/v1/roles/:id to rename an owned job role. */
func (controller *RoleController) Update(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	roleID, validID := shared.ParsePathID(fiberContext, "id")
	if !validID {
		return responses.Error(fiberContext, http.StatusBadRequest, "invalid role id")
	}

	var requestPayload models.RoleRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	role, serviceError := controller.service.Update(userID, roleID, requestPayload)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.OK(fiberContext, role)
}

/** Delete handles DELETE /api/v1/roles/:id to delete an owned job role. */
func (controller *RoleController) Delete(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	roleID, validID := shared.ParsePathID(fiberContext, "id")
	if !validID {
		return responses.Error(fiberContext, http.StatusBadRequest, "invalid role id")
	}

	if serviceError := controller.service.Delete(userID, roleID); serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.Message(fiberContext, http.StatusOK, "role deleted")
}
