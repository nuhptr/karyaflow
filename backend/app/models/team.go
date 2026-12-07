package models

import "time"

/**
 * Team represents a department or working group within a company.
 */
type Team struct {
	ID             int64     `json:"id" bson:"_id"`
	CompanyID      int64     `json:"company_id" bson:"company_id"`
	Name           string    `json:"name" bson:"name"`
	Icon           string    `json:"icon" bson:"icon"`
	EmployeesCount int       `json:"employees_count" bson:"-"`
	CreatedAt      time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" bson:"updated_at"`
}

/**
 * TeamRequest holds create and update input payloads for team endpoints.
 */
type TeamRequest struct {
	CompanyID int64  `json:"company_id"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
}
