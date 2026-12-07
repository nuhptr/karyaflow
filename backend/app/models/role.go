package models

import "time"

/**
 * Role represents a job role defined within a company along with its
 * hydrated list of responsibilities for API responses.
 */
type Role struct {
	ID               int64            `json:"id" bson:"_id"`
	CompanyID        int64            `json:"company_id" bson:"company_id"`
	Name             string           `json:"name" bson:"name"`
	EmployeesCount   int              `json:"employees_count" bson:"-"`
	Responsibilities []Responsibility `json:"responsibilities,omitempty" bson:"-"`
	CreatedAt        time.Time        `json:"created_at" bson:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at" bson:"updated_at"`
}

/**
 * RoleRequest holds create and update input payloads for role endpoints.
 */
type RoleRequest struct {
	CompanyID int64  `json:"company_id"`
	Name      string `json:"name"`
}

/**
 * Responsibility represents a specific duty assigned to a role.
 */
type Responsibility struct {
	ID        int64     `json:"id" bson:"_id"`
	RoleID    int64     `json:"role_id" bson:"role_id"`
	Name      string    `json:"name" bson:"name"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}

/**
 * ResponsibilityRequest holds create input payloads for responsibility endpoints.
 */
type ResponsibilityRequest struct {
	RoleID int64  `json:"role_id"`
	Name   string `json:"name"`
}
