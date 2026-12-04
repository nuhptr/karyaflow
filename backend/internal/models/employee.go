package models

import "time"

// Employee represents a staff member belonging to a company, team, and role.
type Employee struct {
	ID        int64     `json:"id"`
	CompanyID int64     `json:"company_id"`
	TeamID    int64     `json:"team_id"`
	RoleID    int64     `json:"role_id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Gender    string    `json:"gender"`
	Age       int       `json:"age"`
	Phone     string    `json:"phone"`
	Photo     string    `json:"photo"`
	Verified  bool      `json:"verified"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// EmployeeRequest holds create/update payload for an employee.
type EmployeeRequest struct {
	CompanyID int64  `json:"company_id"`
	TeamID    int64  `json:"team_id"`
	RoleID    int64  `json:"role_id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Gender    string `json:"gender"`
	Age       int    `json:"age"`
	Phone     string `json:"phone"`
	Photo     string `json:"photo"`
	Verified  bool   `json:"verified"`
}
