package hris

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/nuhptr/karyaflow/backend/app/controllers/shared"
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/responses"
	hrisservice "github.com/nuhptr/karyaflow/backend/app/services/hris"
)

/** TeamController handles HTTP CRUD requests for teams under owned companies. */
type TeamController struct {
	service *hrisservice.TeamService
}

/** NewTeamController constructs a TeamController backed by TeamService. */
func NewTeamController(service *hrisservice.TeamService) *TeamController {
	return &TeamController{service: service}
}

/** List handles GET /api/v1/teams?company_id=... to list teams in a company. */
func (controller *TeamController) List(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	companyID, validCompany := shared.ParseQueryID(fiberContext, "company_id")
	if !validCompany {
		return responses.Error(fiberContext, http.StatusBadRequest, "valid company_id query param is required")
	}

	teams, serviceError := controller.service.List(userID, companyID)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.OK(fiberContext, teams)
}

/** Create handles POST /api/v1/teams to create a team in an owned company. */
func (controller *TeamController) Create(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	var requestPayload models.TeamRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	team, serviceError := controller.service.Create(userID, requestPayload)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.Created(fiberContext, team)
}

/** Update handles PUT /api/v1/teams/:id to update an owned team. */
func (controller *TeamController) Update(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	teamID, validID := shared.ParsePathID(fiberContext, "id")
	if !validID {
		return responses.Error(fiberContext, http.StatusBadRequest, "invalid team id")
	}

	var requestPayload models.TeamRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	team, serviceError := controller.service.Update(userID, teamID, requestPayload)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.OK(fiberContext, team)
}

/** Delete handles DELETE /api/v1/teams/:id to remove an owned team. */
func (controller *TeamController) Delete(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	teamID, validID := shared.ParsePathID(fiberContext, "id")
	if !validID {
		return responses.Error(fiberContext, http.StatusBadRequest, "invalid team id")
	}

	if serviceError := controller.service.Delete(userID, teamID); serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.Message(fiberContext, http.StatusOK, "team deleted")
}
