package repositories

import (
	"errors"

	"github.com/nuhptr/karyaflow/backend/internal/models"
)

var (
	ErrNotFound = errors.New("resource not found")
	ErrConflict = errors.New("resource already exists")
)

// UserRepository manages user persistence.
type UserRepository interface {
	CreateUser(u models.User) (models.User, error)
	FindUserByEmail(email string) (models.User, error)
	FindUserByID(id int64) (models.User, error)
}

// CompanyRepository manages company persistence.
type CompanyRepository interface {
	ListCompaniesByOwner(ownerID int64) []models.Company
	FindCompanyByID(id int64) (models.Company, error)
	CreateCompany(c models.Company) (models.Company, error)
	UpdateCompany(c models.Company) (models.Company, error)
	DeleteCompany(id int64) error
}

// TeamRepository manages team persistence.
type TeamRepository interface {
	ListTeamsByCompany(companyID int64) []models.Team
	FindTeamByID(id int64) (models.Team, error)
	CreateTeam(t models.Team) (models.Team, error)
	UpdateTeam(t models.Team) (models.Team, error)
	DeleteTeam(id int64) error
}

// RoleRepository manages role persistence.
type RoleRepository interface {
	ListRolesByCompany(companyID int64) []models.Role
	FindRoleByID(id int64) (models.Role, error)
	CreateRole(r models.Role) (models.Role, error)
	UpdateRole(r models.Role) (models.Role, error)
	DeleteRole(id int64) error
}

// ResponsibilityRepository manages responsibility persistence.
type ResponsibilityRepository interface {
	ListResponsibilitiesByRole(roleID int64) []models.Responsibility
	FindResponsibilityByID(id int64) (models.Responsibility, error)
	CreateResponsibility(r models.Responsibility) (models.Responsibility, error)
	DeleteResponsibility(id int64) error
}

// EmployeeRepository manages employee persistence.
type EmployeeRepository interface {
	ListEmployeesByCompany(companyID int64) []models.Employee
	FindEmployeeByID(id int64) (models.Employee, error)
	CreateEmployee(e models.Employee) (models.Employee, error)
	UpdateEmployee(e models.Employee) (models.Employee, error)
	DeleteEmployee(id int64) error
}
