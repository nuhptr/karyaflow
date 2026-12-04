package models

import "time"

// Role represents a job role within a company.
type Role struct {
	ID               int64            `json:"id"`
	CompanyID        int64            `json:"company_id"`
	Name             string           `json:"name"`
	Responsibilities []Responsibility `json:"responsibilities,omitempty"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

// RoleRequest holds create/update payload for a role.
type RoleRequest struct {
	CompanyID int64  `json:"company_id"`
	Name      string `json:"name"`
}

// Responsibility represents a duty assigned to a specific role.
type Responsibility struct {
	ID        int64     `json:"id"`
	RoleID    int64     `json:"role_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// ResponsibilityRequest holds create payload for a responsibility.
type ResponsibilityRequest struct {
	RoleID int64  `json:"role_id"`
	Name   string `json:"name"`
}
