package requests

import "fmt"

type LoomAvailability struct {
	LoomNo        int  `json:"loom_no"`
	HasActiveWarp bool `json:"has_active_warp"`
	WarpTotal     int  `json:"warp_total"`
	TotalWoven    int  `json:"total_woven"`
	PendingCount  int  `json:"pending_count"`
	Remaining     int  `json:"remaining"`
	CanSubmit     bool `json:"can_submit"`
}

func (r *Repository) ensureDefaultLooms() {
	for i := 1; i <= 6; i++ {
		_, _ = r.db.Exec("INSERT IGNORE INTO looms (loom_no) VALUES (?)", i)
	}
}

func (r *Repository) ListLoomAvailability() ([]LoomAvailability, error) {
	r.ensureDefaultLooms()
	rows, err := r.db.Query(`
		SELECT l.loom_no,
			lm.id IS NOT NULL,
			COALESCE(lm.warp_total, 0),
			COALESCE((
				SELECT SUM(wp.saree_count) FROM worker_production wp
				WHERE wp.loom_month_id = lm.id AND wp.loom_id = l.id
			), 0),
			COALESCE((
				SELECT SUM(pr.saree_count) FROM production_requests pr
				WHERE pr.loom_id = l.id AND pr.status = 'pending'
			), 0)
		FROM looms l
		LEFT JOIN loom_month lm ON lm.loom_id = l.id AND lm.month_end IS NULL
		ORDER BY l.loom_no`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []LoomAvailability
	for rows.Next() {
		var la LoomAvailability
		var hasWarp bool
		if err := rows.Scan(&la.LoomNo, &hasWarp, &la.WarpTotal, &la.TotalWoven, &la.PendingCount); err != nil {
			return nil, err
		}
		la.HasActiveWarp = hasWarp && la.WarpTotal > 0
		// Remaining reflects approved production only; it drops when manager accepts.
		available := la.WarpTotal - la.TotalWoven - la.PendingCount
		if available < 0 {
			available = 0
		}
		la.Remaining = la.WarpTotal - la.TotalWoven
		if la.Remaining < 0 {
			la.Remaining = 0
		}
		la.CanSubmit = la.HasActiveWarp && available > 0
		out = append(out, la)
	}
	return out, nil
}

func (r *Repository) CheckLoomCapacity(loomNo, sareeCount int) error {
	if sareeCount <= 0 {
		return fmt.Errorf("saree count must be positive")
	}
	_, _, woven, warpTotal, err := r.GetLoomMonthStats(loomNo)
	if err != nil {
		return fmt.Errorf("loom %d not found", loomNo)
	}
	if warpTotal <= 0 {
		return fmt.Errorf("loom %d has no active warp — ask the manager to start a warp", loomNo)
	}

	loomID, err := r.resolveLoomID(loomNo)
	if err != nil {
		return fmt.Errorf("loom not found")
	}
	var pending int
	_ = r.db.QueryRow(`
		SELECT COALESCE(SUM(saree_count), 0) FROM production_requests
		WHERE loom_id = ? AND status = 'pending'`, loomID).Scan(&pending)

	remaining := warpTotal - woven - pending
	if sareeCount > remaining {
		if remaining <= 0 {
			return fmt.Errorf("loom %d has no remaining capacity (woven %d, pending %d, capacity %d)",
				loomNo, woven, pending, warpTotal)
		}
		return fmt.Errorf("loom %d only has %d sarees remaining (capacity %d, woven %d, pending %d)",
			loomNo, remaining, warpTotal, woven, pending)
	}
	return nil
}
