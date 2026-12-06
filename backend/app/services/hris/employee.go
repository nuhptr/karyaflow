package hris

import (
	"strings"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/services/shared"
)

/** EmployeeService handles employee CRUD and search with company, team, and role checks. */
type EmployeeService struct {
	employees repositories.EmployeeRepository
	teams     repositories.TeamRepository
	roles     repositories.RoleRepository
	companies *CompanyService
}

/** NewEmployeeService constructs an EmployeeService with its injected repositories. */
func NewEmployeeService(
	employees repositories.EmployeeRepository,
	teams repositories.TeamRepository,
	roles repositories.RoleRepository,
	companies *CompanyService,
) *EmployeeService {
	return &EmployeeService{employees: employees, teams: teams, roles: roles, companies: companies}
}

/** List returns employees in filter.CompanyID filtered by optional team, role, and search query. */
func (service *EmployeeService) List(ownerID int64, filter models.EmployeeFilter) ([]models.Employee, error) {
	if ownershipError := service.companies.RequireOwned(ownerID, filter.CompanyID); ownershipError != nil {
		return nil, ownershipError
	}

	all := service.employees.ListEmployeesByCompany(filter.CompanyID)
	query := strings.ToLower(strings.TrimSpace(filter.Search))
	filtered := make([]models.Employee, 0, len(all))

	for _, employee := range all {
		if (filter.TeamID > 0 && employee.TeamID != filter.TeamID) ||
			(filter.RoleID > 0 && employee.RoleID != filter.RoleID) ||
			(query != "" && !strings.Contains(strings.ToLower(employee.Name), query) &&
				!strings.Contains(strings.ToLower(employee.Email), query)) {
			continue
		}

		filtered = append(filtered, employee)
	}

	return filtered, nil
}

/** Create validates input and persists a new employee under an owned company. */
func (service *EmployeeService) Create(ownerID int64, request models.EmployeeRequest) (models.Employee, error) {
	if ownershipError := service.companies.RequireOwned(ownerID, request.CompanyID); ownershipError != nil {
		return models.Employee{}, ownershipError
	}

	employee, buildError := shared.ValidateAndBuildEmployee(request.CompanyID, request, service.teams, service.roles)
	if buildError != nil {
		return models.Employee{}, buildError
	}

	return service.employees.CreateEmployee(employee)
}

/** Update verifies employee ownership, validates input, and persists updates. */
func (service *EmployeeService) Update(ownerID, employeeID int64, request models.EmployeeRequest) (models.Employee, error) {
	existing, lookupError := service.findOwned(ownerID, employeeID)
	if lookupError != nil {
		return models.Employee{}, lookupError
	}

	employee, buildError := shared.ValidateAndBuildEmployee(existing.CompanyID, request, service.teams, service.roles)
	if buildError != nil {
		return models.Employee{}, buildError
	}

	employee.ID = existing.ID

	return service.employees.UpdateEmployee(employee)
}

/** Delete verifies employee ownership and removes the employee record. */
func (service *EmployeeService) Delete(ownerID, employeeID int64) error {
	if _, lookupError := service.findOwned(ownerID, employeeID); lookupError != nil {
		return lookupError
	}

	return service.employees.DeleteEmployee(employeeID)
}

/** findOwned loads an employee and verifies its company is owned by ownerID. */
func (service *EmployeeService) findOwned(ownerID, employeeID int64) (models.Employee, error) {
	return findOwnedByCompany(
		ownerID, employeeID, service.employees.FindEmployeeByID,
		func(employee models.Employee) int64 { return employee.CompanyID }, service.companies,
	)
}
