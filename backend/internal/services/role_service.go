package services

import (
	"errors"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

// RoleService handles role CRUD with company ownership checks.
type RoleService struct {
	roles     repositories.RoleRepository
	resps     repositories.ResponsibilityRepository
	companies *CompanyService
}

// NewRoleService creates a RoleService.
func NewRoleService(
	r repositories.RoleRepository,
	resp repositories.ResponsibilityRepository,
	c *CompanyService,
) *RoleService {
	return &RoleService{roles: r, resps: resp, companies: c}
}

func (s *RoleService) List(ownerID, companyID int64) ([]models.Role, error) {
	if err := ValidatePositiveID(companyID, "company_id"); err != nil {
		return nil, err
	}
	if err := s.companies.VerifyOwnership(ownerID, companyID); err != nil {
		return nil, err
	}
	roles := s.roles.ListRolesByCompany(companyID)
	for i := range roles {
		roles[i].Responsibilities = s.resps.ListResponsibilitiesByRole(roles[i].ID)
	}
	return roles, nil
}

func (s *RoleService) Create(ownerID int64, req models.RoleRequest) (models.Role, error) {
	if err := ValidatePositiveID(req.CompanyID, "company_id"); err != nil {
		return models.Role{}, err
	}
	if err := s.companies.VerifyOwnership(ownerID, req.CompanyID); err != nil {
		return models.Role{}, err
	}
	name, err := ValidateRequired(req.Name, "name", 100)
	if err != nil {
		return models.Role{}, err
	}
	return s.roles.CreateRole(models.Role{
		CompanyID: req.CompanyID, Name: name,
	})
}

func (s *RoleService) Update(ownerID, id int64, req models.RoleRequest) (models.Role, error) {
	existing, err := s.FindOwned(ownerID, id)
	if err != nil {
		return models.Role{}, err
	}
	name, err := ValidateRequired(req.Name, "name", 100)
	if err != nil {
		return models.Role{}, err
	}
	return s.roles.UpdateRole(models.Role{
		ID: existing.ID, CompanyID: existing.CompanyID, Name: name,
	})
}

func (s *RoleService) Delete(ownerID, id int64) error {
	if _, err := s.FindOwned(ownerID, id); err != nil {
		return err
	}
	return s.roles.DeleteRole(id)
}

// FindOwned returns the role if it exists and belongs to a company owned by ownerID.
func (s *RoleService) FindOwned(ownerID, id int64) (models.Role, error) {
	r, err := s.roles.FindRoleByID(id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return models.Role{}, ErrNotFound
		}
		return models.Role{}, err
	}
	if err := s.companies.VerifyOwnership(ownerID, r.CompanyID); err != nil {
		return models.Role{}, err
	}
	return r, nil
}
