package controllers

import (
	"net/http"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/services"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

// ResponsibilityController handles HTTP requests for role responsibilities.
type ResponsibilityController struct {
	service *services.ResponsibilityService
}

// NewResponsibilityController creates a ResponsibilityController.
func NewResponsibilityController(s *services.ResponsibilityService) *ResponsibilityController {
	return &ResponsibilityController{service: s}
}

func (c *ResponsibilityController) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	roleID, valid := parseQueryID(r, "role_id")
	if !valid {
		views.Error(w, http.StatusBadRequest, "valid role_id query param is required")
		return
	}
	items, err := c.service.List(userID, roleID)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	views.OK(w, items)
}

func (c *ResponsibilityController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	var req models.ResponsibilityRequest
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

func (c *ResponsibilityController) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	id, valid := parsePathID(r, "id")
	if !valid {
		views.Error(w, http.StatusBadRequest, "invalid responsibility id")
		return
	}
	if err := c.service.Delete(userID, id); err != nil {
		handleServiceError(w, err)
		return
	}
	views.Message(w, http.StatusOK, "responsibility deleted")
}
