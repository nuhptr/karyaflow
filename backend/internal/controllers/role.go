package controllers

import (
	"net/http"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/services"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

// RoleController handles HTTP requests for roles.
type RoleController struct {
	service *services.RoleService
}

// NewRoleController creates a RoleController.
func NewRoleController(s *services.RoleService) *RoleController {
	return &RoleController{service: s}
}

func (c *RoleController) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	companyID, valid := parseQueryID(r, "company_id")
	if !valid {
		views.Error(w, http.StatusBadRequest, "valid company_id query param is required")
		return
	}
	items, err := c.service.List(userID, companyID)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	views.OK(w, items)
}

func (c *RoleController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	var req models.RoleRequest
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

func (c *RoleController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	id, valid := parsePathID(r, "id")
	if !valid {
		views.Error(w, http.StatusBadRequest, "invalid role id")
		return
	}
	var req models.RoleRequest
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

func (c *RoleController) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	id, valid := parsePathID(r, "id")
	if !valid {
		views.Error(w, http.StatusBadRequest, "invalid role id")
		return
	}
	if err := c.service.Delete(userID, id); err != nil {
		handleServiceError(w, err)
		return
	}
	views.Message(w, http.StatusOK, "role deleted")
}
