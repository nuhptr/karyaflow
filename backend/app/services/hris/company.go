package hris

import (
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/services/shared"
)

/** CompanyService handles company CRUD business rules and tenant ownership checks. */
type CompanyService struct {
	companies repositories.CompanyRepository
	employees repositories.EmployeeRepository
}

/** NewCompanyService constructs a CompanyService backed by company and employee repositories. */
func NewCompanyService(
	companies repositories.CompanyRepository,
	employees repositories.EmployeeRepository,
) *CompanyService {
	return &CompanyService{companies: companies, employees: employees}
}

/** List returns all companies belonging to ownerID hydrated with employee counts. */
func (service *CompanyService) List(ownerID int64) []models.Company {
	companies := service.companies.ListCompaniesByOwner(ownerID)

	for index := range companies {
		companies[index].EmployeesCount = len(service.employees.ListEmployeesByCompany(companies[index].ID))
	}

	return companies
}

/** Create validates company fields and persists a new company for ownerID. */
func (service *CompanyService) Create(ownerID int64, request models.CompanyRequest) (models.Company, error) {
	name, logo, validationError := validateCompanyFields(request)
	if validationError != nil {
		return models.Company{}, validationError
	}

	return service.companies.CreateCompany(models.Company{
		OwnerID: ownerID, Name: name, Logo: logo,
	})
}

/** Update verifies ownership and modifies an existing company's name and logo. */
func (service *CompanyService) Update(ownerID, companyID int64, request models.CompanyRequest) (models.Company, error) {
	if ownershipError := service.VerifyOwnership(ownerID, companyID); ownershipError != nil {
		return models.Company{}, ownershipError
	}

	name, logo, validationError := validateCompanyFields(request)
	if validationError != nil {
		return models.Company{}, validationError
	}

	return service.companies.UpdateCompany(models.Company{
		ID: companyID, OwnerID: ownerID, Name: name, Logo: logo,
	})
}

/** Delete verifies ownership and removes the company from storage. */
func (service *CompanyService) Delete(ownerID, companyID int64) error {
	if ownershipError := service.VerifyOwnership(ownerID, companyID); ownershipError != nil {
		return ownershipError
	}

	return service.companies.DeleteCompany(companyID)
}

/** RequireOwned validates companyID is positive and verifies caller ownership. */
func (service *CompanyService) RequireOwned(ownerID, companyID int64) error {
	if validationError := shared.ValidatePositiveID(companyID, "company_id"); validationError != nil {
		return validationError
	}

	return service.VerifyOwnership(ownerID, companyID)
}

/** VerifyOwnership enforces multi-tenant isolation by checking companyID belongs to ownerID. */
func (service *CompanyService) VerifyOwnership(ownerID, companyID int64) error {
	company, queryError := service.companies.FindCompanyByID(companyID)
	if queryError != nil {
		return shared.MapRepositoryError(queryError)
	}

	if company.OwnerID != ownerID {
		return shared.ErrForbidden
	}

	return nil
}

/** validateCompanyFields validates and normalizes company name and logo fields. */
func validateCompanyFields(request models.CompanyRequest) (string, string, error) {
	name, nameError := shared.ValidateRequired(request.Name, "name", 120)
	if nameError != nil {
		return "", "", nameError
	}

	logo, logoError := shared.ValidateOptional(request.Logo, "logo", 500)
	if logoError != nil {
		return "", "", logoError
	}

	return name, logo, nil
}
