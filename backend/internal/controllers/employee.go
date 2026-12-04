package controllers

import (
	"net/http"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/services"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

// EmployeeController handles HTTP requests for employees.
type EmployeeController struct {
	service *services.EmployeeService
}

// NewEmployeeController creates an EmployeeController.
func NewEmployeeController(s *services.EmployeeService) *EmployeeController {
	return &EmployeeController{service: s}
}

func (c *EmployeeController) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	companyID, valid := parseQueryID(r, "company_id")
	if !valid {
		views.Error(w, http.StatusBadRequest, "valid company_id query param is required")
		return
	}
	teamID, _ := parseQueryID(r, "team_id")
	roleID, _ := parseQueryID(r, "role_id")
	search := r.URL.Query().Get("search")

	items, err := c.service.List(userID, companyID, teamID, roleID, search)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	views.OK(w, items)
}

func (c *EmployeeController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	var req models.EmployeeRequest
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

func (c *EmployeeController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	id, valid := parsePathID(r, "id")
	if !valid {
		views.Error(w, http.StatusBadRequest, "invalid employee id")
		return
	}
	var req models.EmployeeRequest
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

func (c *EmployeeController) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	id, valid := parsePathID(r, "id")
	if !valid {
		views.Error(w, http.StatusBadRequest, "invalid employee id")
		return
	}
	if err := c.service.Delete(userID, id); err != nil {
		handleServiceError(w, err)
		return
	}
	views.Message(w, http.StatusOK, "employee deleted")
}
