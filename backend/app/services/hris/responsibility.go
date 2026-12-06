package hris

import (
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/services/shared"
)

/** ResponsibilityService manages duties under roles owned by the caller. */
type ResponsibilityService struct {
	responsibilities repositories.ResponsibilityRepository
	roles            *RoleService
}

/** NewResponsibilityService constructs a ResponsibilityService. */
func NewResponsibilityService(
	responsibilities repositories.ResponsibilityRepository,
	roles *RoleService,
) *ResponsibilityService {
	return &ResponsibilityService{responsibilities: responsibilities, roles: roles}
}

/** List returns all responsibilities for roleID after verifying role ownership. */
func (service *ResponsibilityService) List(ownerID, roleID int64) ([]models.Responsibility, error) {
	if validationError := shared.ValidatePositiveID(roleID, "role_id"); validationError != nil {
		return nil, validationError
	}

	if _, ownershipError := service.roles.FindOwned(ownerID, roleID); ownershipError != nil {
		return nil, ownershipError
	}

	return service.responsibilities.ListResponsibilitiesByRole(roleID), nil
}

/** Create validates and attaches a new responsibility to an owned role. */
func (service *ResponsibilityService) Create(
	ownerID int64,
	request models.ResponsibilityRequest,
) (models.Responsibility, error) {
	if validationError := shared.ValidatePositiveID(request.RoleID, "role_id"); validationError != nil {
		return models.Responsibility{}, validationError
	}

	if _, ownershipError := service.roles.FindOwned(ownerID, request.RoleID); ownershipError != nil {
		return models.Responsibility{}, ownershipError
	}

	name, nameError := shared.ValidateRequired(request.Name, "name", 150)
	if nameError != nil {
		return models.Responsibility{}, nameError
	}

	return service.responsibilities.CreateResponsibility(models.Responsibility{
		RoleID: request.RoleID, Name: name,
	})
}

/** Delete verifies parent role ownership and deletes the responsibility. */
func (service *ResponsibilityService) Delete(ownerID, responsibilityID int64) error {
	responsibility, queryError := service.responsibilities.FindResponsibilityByID(responsibilityID)
	if queryError != nil {
		return shared.MapRepositoryError(queryError)
	}

	if _, ownershipError := service.roles.FindOwned(ownerID, responsibility.RoleID); ownershipError != nil {
		return ownershipError
	}

	return service.responsibilities.DeleteResponsibility(responsibilityID)
}
