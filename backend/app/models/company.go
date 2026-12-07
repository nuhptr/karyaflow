package models

import "time"

/**
 * Company represents an organization owned by an authenticated HRIS user.
 */
type Company struct {
	ID             int64     `json:"id" bson:"_id"`
	OwnerID        int64     `json:"owner_id" bson:"owner_id"`
	Name           string    `json:"name" bson:"name"`
	Logo           string    `json:"logo" bson:"logo"`
	EmployeesCount int       `json:"employees_count" bson:"-"`
	CreatedAt      time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" bson:"updated_at"`
}

/**
 * CompanyRequest holds create and update input payloads for company endpoints.
 */
type CompanyRequest struct {
	Name string `json:"name"`
	Logo string `json:"logo"`
}
