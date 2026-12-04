package services

import (
	"errors"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

// CompanyService handles company business logic and ownership enforcement.
type CompanyService struct {
	companies repositories.CompanyRepository
}

// NewCompanyService creates a CompanyService.
func NewCompanyService(c repositories.CompanyRepository) *CompanyService {
	return &CompanyService{companies: c}
}

func (s *CompanyService) List(ownerID int64) []models.Company {
	return s.companies.ListCompaniesByOwner(ownerID)
}

func (s *CompanyService) Create(ownerID int64, req models.CompanyRequest) (models.Company, error) {
	name, err := ValidateRequired(req.Name, "name", 120)
	if err != nil {
		return models.Company{}, err
	}
	logo, err := ValidateOptional(req.Logo, "logo", 500)
	if err != nil {
		return models.Company{}, err
	}
	return s.companies.CreateCompany(models.Company{
		OwnerID: ownerID, Name: name, Logo: logo,
	})
}

func (s *CompanyService) Update(ownerID, id int64, req models.CompanyRequest) (models.Company, error) {
	if err := s.VerifyOwnership(ownerID, id); err != nil {
		return models.Company{}, err
	}
	name, err := ValidateRequired(req.Name, "name", 120)
	if err != nil {
		return models.Company{}, err
	}
	logo, err := ValidateOptional(req.Logo, "logo", 500)
	if err != nil {
		return models.Company{}, err
	}
	return s.companies.UpdateCompany(models.Company{
		ID: id, OwnerID: ownerID, Name: name, Logo: logo,
	})
}

func (s *CompanyService) Delete(ownerID, id int64) error {
	if err := s.VerifyOwnership(ownerID, id); err != nil {
		return err
	}
	return s.companies.DeleteCompany(id)
}

// VerifyOwnership checks that companyID exists and is owned by ownerID.
func (s *CompanyService) VerifyOwnership(ownerID, companyID int64) error {
	c, err := s.companies.FindCompanyByID(companyID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	if c.OwnerID != ownerID {
		return ErrForbidden
	}
	return nil
}
