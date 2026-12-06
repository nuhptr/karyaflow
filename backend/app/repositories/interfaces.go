package repositories

import (
	"context"
	"errors"

	"github.com/nuhptr/karyaflow/backend/app/models"
)

var (
	ErrNotFound = errors.New("resource not found")
	ErrConflict = errors.New("resource already exists")
)

/**
 * Store aggregates all domain repository contracts so the composition root
 * can substitute memory.Store or mongodb.Store interchangeably (LSP/DIP).
 */
type Store interface {
	UserRepository
	CompanyRepository
	TeamRepository
	RoleRepository
	ResponsibilityRepository
	EmployeeRepository
	RefreshTokenRepository
	PasswordResetRepository
}

/**
 * PasswordResetRepository persists hashed single-use password reset tokens
 * so password recovery works consistently across store implementations (LSP).
 */
type PasswordResetRepository interface {
	SavePasswordResetToken(requestContext context.Context, token models.PasswordResetToken) error
	FindPasswordResetToken(requestContext context.Context, hash string) (models.PasswordResetToken, error)
	ConsumePasswordResetToken(requestContext context.Context, hash string) error
}

/**
 * RefreshTokenRepository persists hashed rotating refresh tokens and their
 * families so revocation and reuse detection work across processes (LSP).
 */
type RefreshTokenRepository interface {
	SaveRefreshToken(requestContext context.Context, token models.RefreshToken) error
	FindRefreshToken(requestContext context.Context, hash string) (models.RefreshToken, error)
	MarkRefreshTokenUsed(requestContext context.Context, hash string) error
	DeleteRefreshTokenFamily(requestContext context.Context, familyID string) error
}

/**
 * UserRepository manages persistence operations for HRIS user accounts.
 */
type UserRepository interface {
	CreateUser(user models.User) (models.User, error)
	FindUserByEmail(email string) (models.User, error)
	FindUserByID(userID int64) (models.User, error)
	UpdateUserPassword(userID int64, passwordHash string) error
}

/**
 * CompanyRepository manages persistence operations for company records.
 */
type CompanyRepository interface {
	ListCompaniesByOwner(ownerID int64) []models.Company
	FindCompanyByID(companyID int64) (models.Company, error)
	CreateCompany(company models.Company) (models.Company, error)
	UpdateCompany(company models.Company) (models.Company, error)
	DeleteCompany(companyID int64) error
}

/**
 * TeamRepository manages persistence operations for company teams.
 */
type TeamRepository interface {
	ListTeamsByCompany(companyID int64) []models.Team
	FindTeamByID(teamID int64) (models.Team, error)
	CreateTeam(team models.Team) (models.Team, error)
	UpdateTeam(team models.Team) (models.Team, error)
	DeleteTeam(teamID int64) error
}

/**
 * RoleRepository manages persistence operations for job roles.
 */
type RoleRepository interface {
	ListRolesByCompany(companyID int64) []models.Role
	FindRoleByID(roleID int64) (models.Role, error)
	CreateRole(role models.Role) (models.Role, error)
	UpdateRole(role models.Role) (models.Role, error)
	DeleteRole(roleID int64) error
}

/**
 * ResponsibilityRepository manages persistence operations for role duties.
 */
type ResponsibilityRepository interface {
	ListResponsibilitiesByRole(roleID int64) []models.Responsibility
	FindResponsibilityByID(responsibilityID int64) (models.Responsibility, error)
	CreateResponsibility(responsibility models.Responsibility) (models.Responsibility, error)
	DeleteResponsibility(responsibilityID int64) error
}

/**
 * EmployeeRepository manages persistence operations for employee records.
 */
type EmployeeRepository interface {
	ListEmployeesByCompany(companyID int64) []models.Employee
	FindEmployeeByID(employeeID int64) (models.Employee, error)
	CreateEmployee(employee models.Employee) (models.Employee, error)
	UpdateEmployee(employee models.Employee) (models.Employee, error)
	DeleteEmployee(employeeID int64) error
}
