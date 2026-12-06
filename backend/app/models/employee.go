package models

import "time"

/**
 * Employee represents a staff member belonging to a company, team, and role.
 */
type Employee struct {
	ID        int64     `json:"id" bson:"_id"`
	CompanyID int64     `json:"company_id" bson:"company_id"`
	TeamID    int64     `json:"team_id" bson:"team_id"`
	RoleID    int64     `json:"role_id" bson:"role_id"`
	Name      string    `json:"name" bson:"name"`
	Email     string    `json:"email" bson:"email"`
	Gender    string    `json:"gender" bson:"gender"`
	Age       int       `json:"age" bson:"age"`
	Phone     string    `json:"phone" bson:"phone"`
	Photo     string    `json:"photo" bson:"photo"`
	Verified  bool      `json:"verified" bson:"verified"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}

/**
 * EmployeeRequest holds create and update input payloads for employee endpoints.
 */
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

/**
 * EmployeeFilter holds query parameters for filtering company employees.
 */
type EmployeeFilter struct {
	CompanyID int64
	TeamID    int64
	RoleID    int64
	Search    string
}
