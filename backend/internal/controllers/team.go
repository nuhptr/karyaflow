package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/services"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

/**
 * TeamController handles HTTP CRUD requests for teams under owned companies.
 */
type TeamController struct {
	service *services.TeamService
}

/**
 * NewTeamController constructs a TeamController backed by TeamService.
 */
func NewTeamController(service *services.TeamService) *TeamController {
	return &TeamController{service: service}
}

/**
 * List handles GET /api/v1/teams?company_id=... to list teams in a company.
 */
func (ctrl *TeamController) List(ginCtx *gin.Context) {
	userID, valid := requireUserID(ginCtx)
	if !valid {
		return
	}
	companyID, validComp := parseQueryID(ginCtx, "company_id")
	if !validComp {
		views.Error(ginCtx, http.StatusBadRequest, "valid company_id query param is required")
		return
	}
	teams, err := ctrl.service.List(userID, companyID)
	if err != nil {
		handleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, teams)
}

/**
 * Create handles POST /api/v1/teams to create a team in an owned company.
 */
func (ctrl *TeamController) Create(ginCtx *gin.Context) {
	userID, valid := requireUserID(ginCtx)
	if !valid {
		return
	}
	var req models.TeamRequest
	if err := decodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	team, err := ctrl.service.Create(userID, req)
	if err != nil {
		handleServiceError(ginCtx, err)
		return
	}
	views.Created(ginCtx, team)
}

/**
 * Update handles PUT /api/v1/teams/:id to update an owned team.
 */
func (ctrl *TeamController) Update(ginCtx *gin.Context) {
	userID, valid := requireUserID(ginCtx)
	if !valid {
		return
	}
	teamID, validID := parsePathID(ginCtx, "id")
	if !validID {
		views.Error(ginCtx, http.StatusBadRequest, "invalid team id")
		return
	}
	var req models.TeamRequest
	if err := decodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	team, err := ctrl.service.Update(userID, teamID, req)
	if err != nil {
		handleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, team)
}

/**
 * Delete handles DELETE /api/v1/teams/:id to remove an owned team.
 */
func (ctrl *TeamController) Delete(ginCtx *gin.Context) {
	userID, valid := requireUserID(ginCtx)
	if !valid {
		return
	}
	teamID, validID := parsePathID(ginCtx, "id")
	if !validID {
		views.Error(ginCtx, http.StatusBadRequest, "invalid team id")
		return
	}
	if err := ctrl.service.Delete(userID, teamID); err != nil {
		handleServiceError(ginCtx, err)
		return
	}
	views.Message(ginCtx, http.StatusOK, "team deleted")
}
