package hris

import (
	"errors"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
	"github.com/nuhptr/karyaflow/backend/internal/services/shared"
)

/**
 * ResponsibilityService manages duties under roles owned by the caller.
 */
type ResponsibilityService struct {
	resps repositories.ResponsibilityRepository
	roles *RoleService
}

/**
 * NewResponsibilityService constructs a ResponsibilityService.
 */
func NewResponsibilityService(
	resps repositories.ResponsibilityRepository,
	roles *RoleService,
) *ResponsibilityService {
	return &ResponsibilityService{resps: resps, roles: roles}
}

/**
 * List returns all responsibilities for roleID after verifying role ownership.
 */
func (svc *ResponsibilityService) List(ownerID, roleID int64) ([]models.Responsibility, error) {
	if err := shared.ValidatePositiveID(roleID, "role_id"); err != nil {
		return nil, err
	}
	if _, err := svc.roles.FindOwned(ownerID, roleID); err != nil {
		return nil, err
	}
	return svc.resps.ListResponsibilitiesByRole(roleID), nil
}

/**
 * Create validates and attaches a new responsibility to an owned role.
 */
func (svc *ResponsibilityService) Create(
	ownerID int64,
	req models.ResponsibilityRequest,
) (models.Responsibility, error) {
	if err := shared.ValidatePositiveID(req.RoleID, "role_id"); err != nil {
		return models.Responsibility{}, err
	}
	if _, err := svc.roles.FindOwned(ownerID, req.RoleID); err != nil {
		return models.Responsibility{}, err
	}
	name, err := shared.ValidateRequired(req.Name, "name", 150)
	if err != nil {
		return models.Responsibility{}, err
	}
	return svc.resps.CreateResponsibility(models.Responsibility{
		RoleID: req.RoleID, Name: name,
	})
}

/**
 * Delete verifies parent role ownership and deletes the responsibility.
 */
func (svc *ResponsibilityService) Delete(ownerID, respID int64) error {
	resp, err := svc.resps.FindResponsibilityByID(respID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return shared.ErrNotFound
		}
		return err
	}
	if _, err := svc.roles.FindOwned(ownerID, resp.RoleID); err != nil {
		return err
	}
	return svc.resps.DeleteResponsibility(respID)
}
