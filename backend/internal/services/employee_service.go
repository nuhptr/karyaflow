package services

import (
	"errors"
	"strings"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

// EmployeeService handles employee CRUD with company, team, and role checks.
type EmployeeService struct {
	employees repositories.EmployeeRepository
	teams     repositories.TeamRepository
	roles     repositories.RoleRepository
	companies *CompanyService
}

// NewEmployeeService creates an EmployeeService.
func NewEmployeeService(
	e repositories.EmployeeRepository,
	t repositories.TeamRepository,
	r repositories.RoleRepository,
	c *CompanyService,
) *EmployeeService {
	return &EmployeeService{employees: e, teams: t, roles: r, companies: c}
}

func (s *EmployeeService) List(ownerID, companyID, teamID, roleID int64, search string) ([]models.Employee, error) {
	if err := ValidatePositiveID(companyID, "company_id"); err != nil {
		return nil, err
	}
	if err := s.companies.VerifyOwnership(ownerID, companyID); err != nil {
		return nil, err
	}
	all := s.employees.ListEmployeesByCompany(companyID)
	q := strings.ToLower(strings.TrimSpace(search))
	out := make([]models.Employee, 0, len(all))
	for _, e := range all {
		if teamID > 0 && e.TeamID != teamID {
			continue
		}
		if roleID > 0 && e.RoleID != roleID {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(e.Name), q) &&
			!strings.Contains(strings.ToLower(e.Email), q) {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

func (s *EmployeeService) Create(ownerID int64, req models.EmployeeRequest) (models.Employee, error) {
	if err := ValidatePositiveID(req.CompanyID, "company_id"); err != nil {
		return models.Employee{}, err
	}
	if err := s.companies.VerifyOwnership(ownerID, req.CompanyID); err != nil {
		return models.Employee{}, err
	}
	emp, err := s.validateAndBuild(req.CompanyID, req)
	if err != nil {
		return models.Employee{}, err
	}
	return s.employees.CreateEmployee(emp)
}

func (s *EmployeeService) Update(ownerID, id int64, req models.EmployeeRequest) (models.Employee, error) {
	existing, err := s.findOwned(ownerID, id)
	if err != nil {
		return models.Employee{}, err
	}
	emp, err := s.validateAndBuild(existing.CompanyID, req)
	if err != nil {
		return models.Employee{}, err
	}
	emp.ID = existing.ID
	return s.employees.UpdateEmployee(emp)
}

func (s *EmployeeService) Delete(ownerID, id int64) error {
	if _, err := s.findOwned(ownerID, id); err != nil {
		return err
	}
	return s.employees.DeleteEmployee(id)
}

func (s *EmployeeService) findOwned(ownerID, id int64) (models.Employee, error) {
	e, err := s.employees.FindEmployeeByID(id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return models.Employee{}, ErrNotFound
		}
		return models.Employee{}, err
	}
	if err := s.companies.VerifyOwnership(ownerID, e.CompanyID); err != nil {
		return models.Employee{}, err
	}
	return e, nil
}
