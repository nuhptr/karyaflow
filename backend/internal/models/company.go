package models

import "time"

// Company represents an organization owned by a user.
type Company struct {
	ID        int64     `json:"id"`
	OwnerID   int64     `json:"owner_id"`
	Name      string    `json:"name"`
	Logo      string    `json:"logo"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CompanyRequest holds create/update payload for a company.
type CompanyRequest struct {
	Name string `json:"name"`
	Logo string `json:"logo"`
}
