package hris

import (
	"errors"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
	"github.com/nuhptr/karyaflow/backend/internal/services/shared"
)

/**
 * RoleService manages job role CRUD and hydrates role responsibilities.
 */
type RoleService struct {
	roles     repositories.RoleRepository
	resps     repositories.ResponsibilityRepository
	companies *CompanyService
}

/**
 * NewRoleService constructs a RoleService with injected role and company dependencies.
 */
func NewRoleService(
	roles repositories.RoleRepository,
	resps repositories.ResponsibilityRepository,
	companies *CompanyService,
) *RoleService {
	return &RoleService{roles: roles, resps: resps, companies: companies}
}

/**
 * List returns all roles under companyID hydrated with their responsibilities.
 */
func (svc *RoleService) List(ownerID, companyID int64) ([]models.Role, error) {
	if err := shared.ValidatePositiveID(companyID, "company_id"); err != nil {
		return nil, err
	}
	if err := svc.companies.VerifyOwnership(ownerID, companyID); err != nil {
		return nil, err
	}
	roles := svc.roles.ListRolesByCompany(companyID)
	for index := range roles {
		roles[index].Responsibilities = svc.resps.ListResponsibilitiesByRole(roles[index].ID)
	}
	return roles, nil
}

/**
 * Create validates role input, verifies company ownership, and persists the role.
 */
func (svc *RoleService) Create(ownerID int64, req models.RoleRequest) (models.Role, error) {
	if err := shared.ValidatePositiveID(req.CompanyID, "company_id"); err != nil {
		return models.Role{}, err
	}
	if err := svc.companies.VerifyOwnership(ownerID, req.CompanyID); err != nil {
		return models.Role{}, err
	}
	name, err := shared.ValidateRequired(req.Name, "name", 100)
	if err != nil {
		return models.Role{}, err
	}
	return svc.roles.CreateRole(models.Role{
		CompanyID: req.CompanyID, Name: name,
	})
}

/**
 * Update verifies role ownership and renames the job role.
 */
func (svc *RoleService) Update(ownerID, roleID int64, req models.RoleRequest) (models.Role, error) {
	existing, err := svc.FindOwned(ownerID, roleID)
	if err != nil {
		return models.Role{}, err
	}
	name, err := shared.ValidateRequired(req.Name, "name", 100)
	if err != nil {
		return models.Role{}, err
	}
	return svc.roles.UpdateRole(models.Role{
		ID: existing.ID, CompanyID: existing.CompanyID, Name: name,
	})
}

/**
 * Delete verifies role ownership and removes the role record.
 */
func (svc *RoleService) Delete(ownerID, roleID int64) error {
	if _, err := svc.FindOwned(ownerID, roleID); err != nil {
		return err
	}
	return svc.roles.DeleteRole(roleID)
}

/**
 * FindOwned loads a role and verifies its parent company is owned by ownerID.
 */
func (svc *RoleService) FindOwned(ownerID, roleID int64) (models.Role, error) {
	role, err := svc.roles.FindRoleByID(roleID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return models.Role{}, shared.ErrNotFound
		}
		return models.Role{}, err
	}
	if err := svc.companies.VerifyOwnership(ownerID, role.CompanyID); err != nil {
		return models.Role{}, err
	}
	return role, nil
}
