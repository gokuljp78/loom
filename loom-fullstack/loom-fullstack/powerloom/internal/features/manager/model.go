package manager

type LoomStatus struct {
	LoomID              int64  `json:"loom_id"`
	LoomNo              int    `json:"loom_no"`
	MonthID             *int64 `json:"month_id"`
	MonthStart          string `json:"month_start,omitempty"`
	WarpTotal           int    `json:"warp_total"`
	TotalWoven          int    `json:"total_woven"`
	PendingCount        int    `json:"pending_count"`
	Remaining           int    `json:"remaining"`
	MinEditableCapacity int    `json:"min_editable_capacity"`
	HasActiveWarp         bool   `json:"has_active_warp"`
	CanRenew              bool   `json:"can_renew"`
	UpcomingWarpTotal     *int   `json:"upcoming_warp_total,omitempty"`
	UpcomingPrice         *int   `json:"upcoming_price,omitempty"`
	UpcomingStart         string `json:"upcoming_start,omitempty"`
	HasUpcomingWarp       bool   `json:"has_upcoming_warp"`
	CanActivateUpcoming   bool   `json:"can_activate_upcoming"`
}

type WorkerToday struct {
	ID         int64       `json:"id"`
	Name       string      `json:"name"`
	TodayTotal int         `json:"today_total"`
	Looms      []LoomToday `json:"looms"`
}

type LoomToday struct {
	LoomNo int `json:"loom_no"`
	Count  int `json:"count"`
}

type Dashboard struct {
	Looms        []LoomStatus  `json:"looms"`
	WorkersToday []WorkerToday `json:"workers_today"`
}

type PendingWorkerRegistration struct {
	WorkerID  int64  `json:"worker_id"`
	UserID    int64  `json:"user_id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}
