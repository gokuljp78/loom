package requests

import "time"

type ProductionRequest struct {
	ID              int64     `json:"id"`
	WorkerID        int64     `json:"worker_id"`
	WorkerName      string    `json:"worker_name,omitempty"`
	LoomNo          int       `json:"loom_no"`
	SareeCount      int       `json:"saree_count"`
	ProductionDate  string    `json:"production_date"`
	Status          string    `json:"status"`
	ManagerRemarks  *string   `json:"manager_remarks"`
	ReviewedAt      *time.Time `json:"reviewed_at"`
	CreatedAt       time.Time `json:"created_at"`
}
