package hris

import (
	"errors"
	"strings"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
	"github.com/nuhptr/karyaflow/backend/internal/services/shared"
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
	return &EmployeeService{
		employees: employees, teams: teams, roles: roles, companies: companies,
	}
}

/** List returns employees in companyID filtered by optional team, role, and search query. */
func (svc *EmployeeService) List(
	ownerID, companyID, teamID, roleID int64,
	search string,
) ([]models.Employee, error) {
	if err := shared.ValidatePositiveID(companyID, "company_id"); err != nil {
		return nil, err
	}
	if err := svc.companies.VerifyOwnership(ownerID, companyID); err != nil {
		return nil, err
	}
	all := svc.employees.ListEmployeesByCompany(companyID)
	query := strings.ToLower(strings.TrimSpace(search))
	filtered := make([]models.Employee, 0, len(all))
	for _, emp := range all {
		if teamID > 0 && emp.TeamID != teamID {
			continue
		}
		if roleID > 0 && emp.RoleID != roleID {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(emp.Name), query) &&
			!strings.Contains(strings.ToLower(emp.Email), query) {
			continue
		}
		filtered = append(filtered, emp)
	}
	return filtered, nil
}

/** Create validates input and persists a new employee under an owned company. */
func (svc *EmployeeService) Create(ownerID int64, req models.EmployeeRequest) (models.Employee, error) {
	if err := shared.ValidatePositiveID(req.CompanyID, "company_id"); err != nil {
		return models.Employee{}, err
	}
	if err := svc.companies.VerifyOwnership(ownerID, req.CompanyID); err != nil {
		return models.Employee{}, err
	}
	employee, err := shared.ValidateAndBuildEmployee(req.CompanyID, req, svc.teams, svc.roles)
	if err != nil {
		return models.Employee{}, err
	}
	return svc.employees.CreateEmployee(employee)
}

/** Update verifies employee ownership, validates input, and persists updates. */
func (svc *EmployeeService) Update(ownerID, empID int64, req models.EmployeeRequest) (models.Employee, error) {
	existing, err := svc.findOwned(ownerID, empID)
	if err != nil {
		return models.Employee{}, err
	}
	employee, err := shared.ValidateAndBuildEmployee(existing.CompanyID, req, svc.teams, svc.roles)
	if err != nil {
		return models.Employee{}, err
	}
	employee.ID = existing.ID
	return svc.employees.UpdateEmployee(employee)
}

/** Delete verifies employee ownership and removes the employee record. */
func (svc *EmployeeService) Delete(ownerID, empID int64) error {
	if _, err := svc.findOwned(ownerID, empID); err != nil {
		return err
	}
	return svc.employees.DeleteEmployee(empID)
}

/** findOwned loads an employee and verifies its company is owned by ownerID. */
func (svc *EmployeeService) findOwned(ownerID, empID int64) (models.Employee, error) {
	employee, err := svc.employees.FindEmployeeByID(empID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return models.Employee{}, shared.ErrNotFound
		}
		return models.Employee{}, err
	}
	if err := svc.companies.VerifyOwnership(ownerID, employee.CompanyID); err != nil {
		return models.Employee{}, err
	}
	return employee, nil
}
