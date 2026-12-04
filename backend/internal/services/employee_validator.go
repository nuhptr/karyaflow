package services

import "github.com/nuhptr/karyaflow/backend/internal/models"

func (s *EmployeeService) validateAndBuild(companyID int64, req models.EmployeeRequest) (models.Employee, error) {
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
		t, err := s.teams.FindTeamByID(req.TeamID)
		if err != nil || t.CompanyID != companyID {
			return models.Employee{}, validationErr("team does not belong to company")
		}
	}
	if req.RoleID > 0 {
		r, err := s.roles.FindRoleByID(req.RoleID)
		if err != nil || r.CompanyID != companyID {
			return models.Employee{}, validationErr("role does not belong to company")
		}
	}
	return models.Employee{
		CompanyID: companyID, TeamID: req.TeamID, RoleID: req.RoleID,
		Name: name, Email: email, Gender: gender, Age: req.Age,
		Phone: phone, Photo: photo, Verified: req.Verified,
	}, nil
}
