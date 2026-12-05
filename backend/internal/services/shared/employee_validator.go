package shared

import (
	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

/**
 * ValidateAndBuildEmployee validates all employee request fields and cross-checks
 * that referenced team and role IDs belong to the target company.
 */
func ValidateAndBuildEmployee(
	companyID int64,
	req models.EmployeeRequest,
	teams repositories.TeamRepository,
	roles repositories.RoleRepository,
) (models.Employee, error) {
	name, err := ValidateRequired(req.Name, "name", 120)
	if err != nil {
		return models.Employee{}, err
	}

	email, err := ValidateEmail(req.Email)
	if err != nil {
		return models.Employee{}, err
	}

	gender, err := ValidateGender(req.Gender)
	if err != nil {
		return models.Employee{}, err
	}

	if err := ValidateAge(req.Age); err != nil {
		return models.Employee{}, err
	}

	phone, err := ValidateOptional(req.Phone, "phone", 30)
	if err != nil {
		return models.Employee{}, err
	}

	photo, err := ValidateOptional(req.Photo, "photo", 500)
	if err != nil {
		return models.Employee{}, err
	}

	if req.TeamID > 0 {
		team, err := teams.FindTeamByID(req.TeamID)
		if err != nil || team.CompanyID != companyID {
			return models.Employee{}, NewValidationError("team does not belong to company")
		}
	}

	if req.RoleID > 0 {
		role, err := roles.FindRoleByID(req.RoleID)
		if err != nil || role.CompanyID != companyID {
			return models.Employee{}, NewValidationError("role does not belong to company")
		}
	}

	return models.Employee{
		CompanyID: companyID,
		TeamID:    req.TeamID,
		RoleID:    req.RoleID,
		Name:      name,
		Email:     email,
		Gender:    gender,
		Age:       req.Age,
		Phone:     phone,
		Photo:     photo,
		Verified:  req.Verified,
	}, nil
}
