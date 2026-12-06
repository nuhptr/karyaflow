package hris

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/nuhptr/karyaflow/backend/app/controllers/shared"
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/responses"
	hrisservice "github.com/nuhptr/karyaflow/backend/app/services/hris"
)

/** CompanyController handles HTTP CRUD requests for user-owned companies. */
type CompanyController struct {
	service *hrisservice.CompanyService
}

/** NewCompanyController constructs a CompanyController backed by CompanyService. */
func NewCompanyController(service *hrisservice.CompanyService) *CompanyController {
	return &CompanyController{service: service}
}

/** List handles GET /api/v1/companies and returns all companies owned by the caller. */
func (controller *CompanyController) List(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	return responses.OK(fiberContext, controller.service.List(userID))
}

/** Create handles POST /api/v1/companies to create a new company for the caller. */
func (controller *CompanyController) Create(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	var requestPayload models.CompanyRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	company, serviceError := controller.service.Create(userID, requestPayload)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.Created(fiberContext, company)
}

/** Update handles PUT /api/v1/companies/:id to modify an owned company. */
func (controller *CompanyController) Update(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	companyID, validID := shared.ParsePathID(fiberContext, "id")
	if !validID {
		return responses.Error(fiberContext, http.StatusBadRequest, "invalid company id")
	}

	var requestPayload models.CompanyRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	company, serviceError := controller.service.Update(userID, companyID, requestPayload)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.OK(fiberContext, company)
}

/** Delete handles DELETE /api/v1/companies/:id to remove an owned company. */
func (controller *CompanyController) Delete(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	companyID, validID := shared.ParsePathID(fiberContext, "id")
	if !validID {
		return responses.Error(fiberContext, http.StatusBadRequest, "invalid company id")
	}

	if serviceError := controller.service.Delete(userID, companyID); serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.Message(fiberContext, http.StatusOK, "company deleted")
}
