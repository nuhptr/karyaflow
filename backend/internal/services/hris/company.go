package hris

import (
	"errors"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
	"github.com/nuhptr/karyaflow/backend/internal/services/shared"
)

/**
 * CompanyService handles company CRUD business rules and tenant ownership checks.
 */
type CompanyService struct {
	companies repositories.CompanyRepository
}

/**
 * NewCompanyService constructs a CompanyService backed by CompanyRepository.
 */
func NewCompanyService(companies repositories.CompanyRepository) *CompanyService {
	return &CompanyService{companies: companies}
}

/**
 * List returns all companies belonging to ownerID.
 */
func (svc *CompanyService) List(ownerID int64) []models.Company {
	return svc.companies.ListCompaniesByOwner(ownerID)
}

/**
 * Create validates company fields and persists a new company for ownerID.
 */
func (svc *CompanyService) Create(ownerID int64, req models.CompanyRequest) (models.Company, error) {
	name, err := shared.ValidateRequired(req.Name, "name", 120)
	if err != nil {
		return models.Company{}, err
	}
	logo, err := shared.ValidateOptional(req.Logo, "logo", 500)
	if err != nil {
		return models.Company{}, err
	}
	return svc.companies.CreateCompany(models.Company{
		OwnerID: ownerID, Name: name, Logo: logo,
	})
}

/**
 * Update verifies ownership and modifies an existing company's name and logo.
 */
func (svc *CompanyService) Update(ownerID, companyID int64, req models.CompanyRequest) (models.Company, error) {
	if err := svc.VerifyOwnership(ownerID, companyID); err != nil {
		return models.Company{}, err
	}
	name, err := shared.ValidateRequired(req.Name, "name", 120)
	if err != nil {
		return models.Company{}, err
	}
	logo, err := shared.ValidateOptional(req.Logo, "logo", 500)
	if err != nil {
		return models.Company{}, err
	}
	return svc.companies.UpdateCompany(models.Company{
		ID: companyID, OwnerID: ownerID, Name: name, Logo: logo,
	})
}

/**
 * Delete verifies ownership and removes the company from storage.
 */
func (svc *CompanyService) Delete(ownerID, companyID int64) error {
	if err := svc.VerifyOwnership(ownerID, companyID); err != nil {
		return err
	}
	return svc.companies.DeleteCompany(companyID)
}

/**
 * VerifyOwnership enforces multi-tenant isolation by checking companyID belongs to ownerID.
 */
func (svc *CompanyService) VerifyOwnership(ownerID, companyID int64) error {
	company, err := svc.companies.FindCompanyByID(companyID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return shared.ErrNotFound
		}
		return err
	}
	if company.OwnerID != ownerID {
		return shared.ErrForbidden
	}
	return nil
}
