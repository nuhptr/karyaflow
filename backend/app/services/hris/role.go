package hris

import (
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/services/shared"
)

/** RoleService manages job role CRUD and hydrates role responsibilities and member counts. */
type RoleService struct {
	roles            repositories.RoleRepository
	responsibilities repositories.ResponsibilityRepository
	employees        repositories.EmployeeRepository
	companies        *CompanyService
}

/** NewRoleService constructs a RoleService with injected role, employee, and company dependencies. */
func NewRoleService(
	roles repositories.RoleRepository,
	responsibilities repositories.ResponsibilityRepository,
	employees repositories.EmployeeRepository,
	companies *CompanyService,
) *RoleService {
	return &RoleService{
		roles:            roles,
		responsibilities: responsibilities,
		employees:        employees,
		companies:        companies,
	}
}

/** List returns all roles under companyID hydrated with responsibilities and member counts. */
func (service *RoleService) List(ownerID, companyID int64) ([]models.Role, error) {
	if ownershipError := service.companies.RequireOwned(ownerID, companyID); ownershipError != nil {
		return nil, ownershipError
	}

	roles := service.roles.ListRolesByCompany(companyID)
	countsByRole := make(map[int64]int)

	for _, employee := range service.employees.ListEmployeesByCompany(companyID) {
		countsByRole[employee.RoleID]++
	}

	for index := range roles {
		roles[index].EmployeesCount = countsByRole[roles[index].ID]
		roles[index].Responsibilities = service.responsibilities.ListResponsibilitiesByRole(roles[index].ID)
	}

	return roles, nil
}

/** Create validates role input, verifies company ownership, and persists the role. */
func (service *RoleService) Create(ownerID int64, request models.RoleRequest) (models.Role, error) {
	if ownershipError := service.companies.RequireOwned(ownerID, request.CompanyID); ownershipError != nil {
		return models.Role{}, ownershipError
	}

	name, nameError := shared.ValidateRequired(request.Name, "name", 100)
	if nameError != nil {
		return models.Role{}, nameError
	}

	return service.roles.CreateRole(models.Role{
		CompanyID: request.CompanyID, Name: name,
	})
}

/** Update verifies role ownership and renames the job role. */
func (service *RoleService) Update(ownerID, roleID int64, request models.RoleRequest) (models.Role, error) {
	existing, lookupError := service.FindOwned(ownerID, roleID)
	if lookupError != nil {
		return models.Role{}, lookupError
	}

	name, nameError := shared.ValidateRequired(request.Name, "name", 100)
	if nameError != nil {
		return models.Role{}, nameError
	}

	return service.roles.UpdateRole(models.Role{
		ID: existing.ID, CompanyID: existing.CompanyID, Name: name,
	})
}

/** Delete verifies role ownership and removes the role record. */
func (service *RoleService) Delete(ownerID, roleID int64) error {
	if _, lookupError := service.FindOwned(ownerID, roleID); lookupError != nil {
		return lookupError
	}

	return service.roles.DeleteRole(roleID)
}

/** FindOwned loads a role and verifies its parent company is owned by ownerID. */
func (service *RoleService) FindOwned(ownerID, roleID int64) (models.Role, error) {
	return findOwnedByCompany(
		ownerID, roleID, service.roles.FindRoleByID,
		func(role models.Role) int64 { return role.CompanyID }, service.companies,
	)
}
