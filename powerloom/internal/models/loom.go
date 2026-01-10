package models
import "time"

type LoomMonthSummary struct {
	ID          int64      `json:"id"`
	LoomNo      int        `json:"loom_no"`
	Month       string     `json:"month"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date"` // NULL = ongoing
	TotalSarees int64      `json:"total_sarees"`
}
