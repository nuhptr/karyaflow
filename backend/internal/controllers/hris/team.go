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
 * TeamController handles HTTP CRUD requests for teams under owned companies.
 */
type TeamController struct {
	service *hrissvc.TeamService
}

/**
 * NewTeamController constructs a TeamController backed by TeamService.
 */
func NewTeamController(service *hrissvc.TeamService) *TeamController {
	return &TeamController{service: service}
}

/**
 * List handles GET /api/v1/teams?company_id=... to list teams in a company.
 */
func (ctrl *TeamController) List(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	companyID, validComp := shared.ParseQueryID(ginCtx, "company_id")
	if !validComp {
		views.Error(ginCtx, http.StatusBadRequest, "valid company_id query param is required")
		return
	}
	teams, err := ctrl.service.List(userID, companyID)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, teams)
}

/**
 * Create handles POST /api/v1/teams to create a team in an owned company.
 */
func (ctrl *TeamController) Create(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	var req models.TeamRequest
	if err := shared.DecodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	team, err := ctrl.service.Create(userID, req)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.Created(ginCtx, team)
}

/**
 * Update handles PUT /api/v1/teams/:id to update an owned team.
 */
func (ctrl *TeamController) Update(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	teamID, validID := shared.ParsePathID(ginCtx, "id")
	if !validID {
		views.Error(ginCtx, http.StatusBadRequest, "invalid team id")
		return
	}
	var req models.TeamRequest
	if err := shared.DecodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	team, err := ctrl.service.Update(userID, teamID, req)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, team)
}

/**
 * Delete handles DELETE /api/v1/teams/:id to remove an owned team.
 */
func (ctrl *TeamController) Delete(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	teamID, validID := shared.ParsePathID(ginCtx, "id")
	if !validID {
		views.Error(ginCtx, http.StatusBadRequest, "invalid team id")
		return
	}
	if err := ctrl.service.Delete(userID, teamID); err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.Message(ginCtx, http.StatusOK, "team deleted")
}
