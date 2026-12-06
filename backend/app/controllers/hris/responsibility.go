package hris

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/nuhptr/karyaflow/backend/app/controllers/shared"
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/responses"
	hrisservice "github.com/nuhptr/karyaflow/backend/app/services/hris"
)

/** ResponsibilityController handles HTTP requests for role responsibilities. */
type ResponsibilityController struct {
	service *hrisservice.ResponsibilityService
}

/** NewResponsibilityController constructs a ResponsibilityController backed by ResponsibilityService. */
func NewResponsibilityController(service *hrisservice.ResponsibilityService) *ResponsibilityController {
	return &ResponsibilityController{service: service}
}

/** List handles GET /api/v1/responsibilities?role_id=... to list role duties. */
func (controller *ResponsibilityController) List(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	roleID, validRole := shared.ParseQueryID(fiberContext, "role_id")
	if !validRole {
		return responses.Error(fiberContext, http.StatusBadRequest, "valid role_id query param is required")
	}

	items, serviceError := controller.service.List(userID, roleID)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.OK(fiberContext, items)
}

/** Create handles POST /api/v1/responsibilities to add a duty to an owned role. */
func (controller *ResponsibilityController) Create(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	var requestPayload models.ResponsibilityRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	item, serviceError := controller.service.Create(userID, requestPayload)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.Created(fiberContext, item)
}

/** Delete handles DELETE /api/v1/responsibilities/:id to remove a role duty. */
func (controller *ResponsibilityController) Delete(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	responsibilityID, validID := shared.ParsePathID(fiberContext, "id")
	if !validID {
		return responses.Error(fiberContext, http.StatusBadRequest, "invalid responsibility id")
	}

	if serviceError := controller.service.Delete(userID, responsibilityID); serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.Message(fiberContext, http.StatusOK, "responsibility deleted")
}
