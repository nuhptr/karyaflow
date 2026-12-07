package hris

import (
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/services/shared"
)

/** TeamService handles team CRUD operations while enforcing company ownership. */
type TeamService struct {
	teams     repositories.TeamRepository
	employees repositories.EmployeeRepository
	companies *CompanyService
}

/** NewTeamService constructs a TeamService with injected team, employee, and company dependencies. */
func NewTeamService(
	teams repositories.TeamRepository,
	employees repositories.EmployeeRepository,
	companies *CompanyService,
) *TeamService {
	return &TeamService{teams: teams, employees: employees, companies: companies}
}

/** List returns all teams under companyID hydrated with assigned employee counts. */
func (service *TeamService) List(ownerID, companyID int64) ([]models.Team, error) {
	if ownershipError := service.companies.RequireOwned(ownerID, companyID); ownershipError != nil {
		return nil, ownershipError
	}

	teams := service.teams.ListTeamsByCompany(companyID)
	countsByTeam := make(map[int64]int)

	for _, employee := range service.employees.ListEmployeesByCompany(companyID) {
		countsByTeam[employee.TeamID]++
	}

	for index := range teams {
		teams[index].EmployeesCount = countsByTeam[teams[index].ID]
	}

	return teams, nil
}

/** Create validates team fields, checks company ownership, and creates a team. */
func (service *TeamService) Create(ownerID int64, request models.TeamRequest) (models.Team, error) {
	if ownershipError := service.companies.RequireOwned(ownerID, request.CompanyID); ownershipError != nil {
		return models.Team{}, ownershipError
	}

	name, icon, validationError := validateTeamFields(request)
	if validationError != nil {
		return models.Team{}, validationError
	}

	return service.teams.CreateTeam(models.Team{
		CompanyID: request.CompanyID, Name: name, Icon: icon,
	})
}

/** Update verifies team ownership and updates its name and icon. */
func (service *TeamService) Update(ownerID, teamID int64, request models.TeamRequest) (models.Team, error) {
	existing, lookupError := service.findOwned(ownerID, teamID)
	if lookupError != nil {
		return models.Team{}, lookupError
	}

	name, icon, validationError := validateTeamFields(request)
	if validationError != nil {
		return models.Team{}, validationError
	}

	return service.teams.UpdateTeam(models.Team{
		ID: existing.ID, CompanyID: existing.CompanyID, Name: name, Icon: icon,
	})
}

/** Delete verifies team ownership and removes the team record. */
func (service *TeamService) Delete(ownerID, teamID int64) error {
	if _, lookupError := service.findOwned(ownerID, teamID); lookupError != nil {
		return lookupError
	}

	return service.teams.DeleteTeam(teamID)
}

/** findOwned loads a team and checks that its parent company is owned by ownerID. */
func (service *TeamService) findOwned(ownerID, teamID int64) (models.Team, error) {
	return findOwnedByCompany(
		ownerID, teamID, service.teams.FindTeamByID,
		func(team models.Team) int64 { return team.CompanyID }, service.companies,
	)
}

/** validateTeamFields validates and normalizes team name and icon fields. */
func validateTeamFields(request models.TeamRequest) (string, string, error) {
	name, nameError := shared.ValidateRequired(request.Name, "name", 100)
	if nameError != nil {
		return "", "", nameError
	}

	icon, iconError := shared.ValidateOptional(request.Icon, "icon", 250)
	if iconError != nil {
		return "", "", iconError
	}

	return name, icon, nil
}
