package services

import (
	"errors"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

// ResponsibilityService manages responsibilities under owned roles.
type ResponsibilityService struct {
	resps repositories.ResponsibilityRepository
	roles *RoleService
}

// NewResponsibilityService creates a ResponsibilityService.
func NewResponsibilityService(
	resp repositories.ResponsibilityRepository,
	roles *RoleService,
) *ResponsibilityService {
	return &ResponsibilityService{resps: resp, roles: roles}
}

func (s *ResponsibilityService) List(ownerID, roleID int64) ([]models.Responsibility, error) {
	if err := ValidatePositiveID(roleID, "role_id"); err != nil {
		return nil, err
	}
	if _, err := s.roles.FindOwned(ownerID, roleID); err != nil {
		return nil, err
	}
	return s.resps.ListResponsibilitiesByRole(roleID), nil
}

func (s *ResponsibilityService) Create(
	ownerID int64,
	req models.ResponsibilityRequest,
) (models.Responsibility, error) {
	if err := ValidatePositiveID(req.RoleID, "role_id"); err != nil {
		return models.Responsibility{}, err
	}
	if _, err := s.roles.FindOwned(ownerID, req.RoleID); err != nil {
		return models.Responsibility{}, err
	}
	name, err := ValidateRequired(req.Name, "name", 150)
	if err != nil {
		return models.Responsibility{}, err
	}
	return s.resps.CreateResponsibility(models.Responsibility{
		RoleID: req.RoleID, Name: name,
	})
}

func (s *ResponsibilityService) Delete(ownerID, id int64) error {
	r, err := s.resps.FindResponsibilityByID(id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	if _, err := s.roles.FindOwned(ownerID, r.RoleID); err != nil {
		return err
	}
	return s.resps.DeleteResponsibility(id)
}
