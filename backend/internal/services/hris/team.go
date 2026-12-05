package hris

import (
	"errors"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
	"github.com/nuhptr/karyaflow/backend/internal/services/shared"
)

/**
 * TeamService handles team CRUD operations while enforcing company ownership.
 */
type TeamService struct {
	teams     repositories.TeamRepository
	companies *CompanyService
}

/**
 * NewTeamService constructs a TeamService with injected team and company dependencies.
 */
func NewTeamService(teams repositories.TeamRepository, companies *CompanyService) *TeamService {
	return &TeamService{teams: teams, companies: companies}
}

/**
 * List returns all teams under companyID after verifying caller ownership.
 */
func (svc *TeamService) List(ownerID, companyID int64) ([]models.Team, error) {
	if err := shared.ValidatePositiveID(companyID, "company_id"); err != nil {
		return nil, err
	}
	if err := svc.companies.VerifyOwnership(ownerID, companyID); err != nil {
		return nil, err
	}
	return svc.teams.ListTeamsByCompany(companyID), nil
}

/**
 * Create validates team fields, checks company ownership, and creates a team.
 */
func (svc *TeamService) Create(ownerID int64, req models.TeamRequest) (models.Team, error) {
	if err := shared.ValidatePositiveID(req.CompanyID, "company_id"); err != nil {
		return models.Team{}, err
	}
	if err := svc.companies.VerifyOwnership(ownerID, req.CompanyID); err != nil {
		return models.Team{}, err
	}
	name, err := shared.ValidateRequired(req.Name, "name", 100)
	if err != nil {
		return models.Team{}, err
	}
	icon, err := shared.ValidateOptional(req.Icon, "icon", 250)
	if err != nil {
		return models.Team{}, err
	}
	return svc.teams.CreateTeam(models.Team{
		CompanyID: req.CompanyID, Name: name, Icon: icon,
	})
}

/**
 * Update verifies team ownership and updates its name and icon.
 */
func (svc *TeamService) Update(ownerID, teamID int64, req models.TeamRequest) (models.Team, error) {
	existing, err := svc.findOwned(ownerID, teamID)
	if err != nil {
		return models.Team{}, err
	}
	name, err := shared.ValidateRequired(req.Name, "name", 100)
	if err != nil {
		return models.Team{}, err
	}
	icon, err := shared.ValidateOptional(req.Icon, "icon", 250)
	if err != nil {
		return models.Team{}, err
	}
	return svc.teams.UpdateTeam(models.Team{
		ID: existing.ID, CompanyID: existing.CompanyID, Name: name, Icon: icon,
	})
}

/**
 * Delete verifies team ownership and removes the team record.
 */
func (svc *TeamService) Delete(ownerID, teamID int64) error {
	if _, err := svc.findOwned(ownerID, teamID); err != nil {
		return err
	}
	return svc.teams.DeleteTeam(teamID)
}

/**
 * findOwned loads a team and checks that its parent company is owned by ownerID.
 */
func (svc *TeamService) findOwned(ownerID, teamID int64) (models.Team, error) {
	team, err := svc.teams.FindTeamByID(teamID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return models.Team{}, shared.ErrNotFound
		}
		return models.Team{}, err
	}
	if err := svc.companies.VerifyOwnership(ownerID, team.CompanyID); err != nil {
		return models.Team{}, err
	}
	return team, nil
}
