package looms

import "time"

type Loom struct {
	ID       int64  `json:"id"`
	LoomNo   int    `json:"loom_no"`
	WorkerID *int64 `json:"worker_id"`
}

type LoomMonthSummary struct {
	ID          int64      `json:"id"`
	LoomNo      int        `json:"loom_no"`
	Month       string     `json:"month"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	TotalSarees int64      `json:"total_sarees"`
}

type LoomMonthDetail struct {
	ID          int64      `json:"id"`
	LoomNo      int        `json:"loom_no"`
	Month       string     `json:"month"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	TotalSarees int64      `json:"total_sarees"`
	PriceSlabs  []PriceSlab `json:"price_slabs"`
}

type PriceSlab struct {
	ID    int64 `json:"id"`
	From  int   `json:"from"`
	To    int   `json:"to"`
	Price int   `json:"price"`
}
