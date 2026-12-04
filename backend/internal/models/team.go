package models

import "time"

// Team represents a department or team within a company.
type Team struct {
	ID        int64     `json:"id"`
	CompanyID int64     `json:"company_id"`
	Name      string    `json:"name"`
	Icon      string    `json:"icon"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TeamRequest holds create/update payload for a team.
type TeamRequest struct {
	CompanyID int64  `json:"company_id"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
}
