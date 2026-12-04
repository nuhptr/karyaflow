package services

import (
	"errors"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

// TeamService handles team CRUD with company ownership checks.
type TeamService struct {
	teams     repositories.TeamRepository
	companies *CompanyService
}

// NewTeamService creates a TeamService.
func NewTeamService(t repositories.TeamRepository, c *CompanyService) *TeamService {
	return &TeamService{teams: t, companies: c}
}

func (s *TeamService) List(ownerID, companyID int64) ([]models.Team, error) {
	if err := ValidatePositiveID(companyID, "company_id"); err != nil {
		return nil, err
	}
	if err := s.companies.VerifyOwnership(ownerID, companyID); err != nil {
		return nil, err
	}
	return s.teams.ListTeamsByCompany(companyID), nil
}

func (s *TeamService) Create(ownerID int64, req models.TeamRequest) (models.Team, error) {
	if err := ValidatePositiveID(req.CompanyID, "company_id"); err != nil {
		return models.Team{}, err
	}
	if err := s.companies.VerifyOwnership(ownerID, req.CompanyID); err != nil {
		return models.Team{}, err
	}
	name, err := ValidateRequired(req.Name, "name", 100)
	if err != nil {
		return models.Team{}, err
	}
	icon, err := ValidateOptional(req.Icon, "icon", 250)
	if err != nil {
		return models.Team{}, err
	}
	return s.teams.CreateTeam(models.Team{
		CompanyID: req.CompanyID, Name: name, Icon: icon,
	})
}

func (s *TeamService) Update(ownerID, id int64, req models.TeamRequest) (models.Team, error) {
	existing, err := s.findOwned(ownerID, id)
	if err != nil {
		return models.Team{}, err
	}
	name, err := ValidateRequired(req.Name, "name", 100)
	if err != nil {
		return models.Team{}, err
	}
	icon, err := ValidateOptional(req.Icon, "icon", 250)
	if err != nil {
		return models.Team{}, err
	}
	return s.teams.UpdateTeam(models.Team{
		ID: existing.ID, CompanyID: existing.CompanyID, Name: name, Icon: icon,
	})
}

func (s *TeamService) Delete(ownerID, id int64) error {
	if _, err := s.findOwned(ownerID, id); err != nil {
		return err
	}
	return s.teams.DeleteTeam(id)
}

func (s *TeamService) findOwned(ownerID, id int64) (models.Team, error) {
	t, err := s.teams.FindTeamByID(id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return models.Team{}, ErrNotFound
		}
		return models.Team{}, err
	}
	if err := s.companies.VerifyOwnership(ownerID, t.CompanyID); err != nil {
		return models.Team{}, err
	}
	return t, nil
}
