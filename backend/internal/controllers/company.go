package controllers

import (
	"net/http"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/services"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

// CompanyController handles HTTP requests for companies.
type CompanyController struct {
	service *services.CompanyService
}

// NewCompanyController creates a CompanyController.
func NewCompanyController(s *services.CompanyService) *CompanyController {
	return &CompanyController{service: s}
}

func (c *CompanyController) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	views.OK(w, c.service.List(userID))
}

func (c *CompanyController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	var req models.CompanyRequest
	if err := decodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := c.service.Create(userID, req)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	views.Created(w, item)
}

func (c *CompanyController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	id, valid := parsePathID(r, "id")
	if !valid {
		views.Error(w, http.StatusBadRequest, "invalid company id")
		return
	}
	var req models.CompanyRequest
	if err := decodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := c.service.Update(userID, id, req)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	views.OK(w, item)
}

func (c *CompanyController) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	id, valid := parsePathID(r, "id")
	if !valid {
		views.Error(w, http.StatusBadRequest, "invalid company id")
		return
	}
	if err := c.service.Delete(userID, id); err != nil {
		handleServiceError(w, err)
		return
	}
	views.Message(w, http.StatusOK, "company deleted")
}
