package shared

import (
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

/**
 * ValidateAndBuildEmployee validates all employee request fields and cross-checks
 * that referenced team and role IDs belong to the target company.
 */
func ValidateAndBuildEmployee(
	companyID int64,
	request models.EmployeeRequest,
	teams repositories.TeamRepository,
	roles repositories.RoleRepository,
) (models.Employee, error) {
	name, nameError := ValidateRequired(request.Name, "name", 120)
	if nameError != nil {
		return models.Employee{}, nameError
	}

	email, emailError := ValidateEmail(request.Email)
	if emailError != nil {
		return models.Employee{}, emailError
	}

	gender, genderError := ValidateGender(request.Gender)
	if genderError != nil {
		return models.Employee{}, genderError
	}

	if ageError := ValidateAge(request.Age); ageError != nil {
		return models.Employee{}, ageError
	}

	phone, phoneError := ValidateOptional(request.Phone, "phone", 30)
	if phoneError != nil {
		return models.Employee{}, phoneError
	}

	photo, photoError := ValidateOptional(request.Photo, "photo", 500)
	if photoError != nil {
		return models.Employee{}, photoError
	}

	if request.TeamID > 0 {
		team, teamError := teams.FindTeamByID(request.TeamID)
		if teamError != nil || team.CompanyID != companyID {
			return models.Employee{}, NewValidationError("team does not belong to company")
		}
	}

	if request.RoleID > 0 {
		role, roleError := roles.FindRoleByID(request.RoleID)
		if roleError != nil || role.CompanyID != companyID {
			return models.Employee{}, NewValidationError("role does not belong to company")
		}
	}

	return models.Employee{
		CompanyID: companyID,
		TeamID:    request.TeamID,
		RoleID:    request.RoleID,
		Name:      name,
		Email:     email,
		Gender:    gender,
		Age:       request.Age,
		Phone:     phone,
		Photo:     photo,
		Verified:  request.Verified,
	}, nil
}
