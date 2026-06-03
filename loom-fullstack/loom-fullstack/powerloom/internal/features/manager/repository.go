package manager

import (
	"database/sql"
	"fmt"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) EnsureDefaultLooms() {
	for i := 1; i <= 6; i++ {
		_, _ = r.db.Exec("INSERT IGNORE INTO looms (loom_no) VALUES (?)", i)
	}
}

func (r *Repository) GetDashboard() (*Dashboard, error) {
	r.EnsureDefaultLooms()
	looms, err := r.listLoomStatus()
	if err != nil {
		return nil, err
	}
	workers, err := r.listWorkersToday()
	if err != nil {
		return nil, err
	}
	return &Dashboard{Looms: looms, WorkersToday: workers}, nil
}

func (r *Repository) listLoomStatus() ([]LoomStatus, error) {
	rows, err := r.db.Query(`
		SELECT l.id, l.loom_no, lm.id, lm.month_start, COALESCE(lm.warp_total, 0),
			COALESCE((
				SELECT SUM(wp.saree_count) FROM worker_production wp
				WHERE wp.loom_month_id = lm.id AND wp.loom_id = l.id
			), 0),
			COALESCE((
				SELECT SUM(pr.saree_count) FROM production_requests pr
				WHERE pr.loom_id = l.id AND pr.status = 'pending'
			), 0),
			lm.upcoming_warp_total, lm.upcoming_price, lm.upcoming_start
		FROM looms l
		LEFT JOIN loom_month lm ON lm.loom_id = l.id AND lm.month_end IS NULL
		ORDER BY l.loom_no`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byLoom := make(map[int64]*LoomStatus)
	order := []int64{}
	for rows.Next() {
		var loomID int64
		var loomNo int
		var monthID sql.NullInt64
		var monthStart sql.NullTime
		var warpTotal, totalWoven, pendingCount int
		var upcomingTotal, upcomingPrice sql.NullInt64
		var upcomingStart sql.NullTime

		if err := rows.Scan(&loomID, &loomNo, &monthID, &monthStart, &warpTotal, &totalWoven, &pendingCount,
			&upcomingTotal, &upcomingPrice, &upcomingStart); err != nil {
			return nil, err
		}

		st, ok := byLoom[loomID]
		if !ok {
			st = &LoomStatus{LoomID: loomID, LoomNo: loomNo}
			byLoom[loomID] = st
			order = append(order, loomID)
		}
		if monthID.Valid {
			mid := monthID.Int64
			st.MonthID = &mid
			st.HasActiveWarp = true
			st.WarpTotal = warpTotal
			st.TotalWoven = int(totalWoven)
			st.PendingCount = pendingCount
			if monthStart.Valid {
				st.MonthStart = monthStart.Time.Format("2006-01-02")
			}
			if upcomingTotal.Valid && upcomingTotal.Int64 > 0 {
				v := int(upcomingTotal.Int64)
				st.UpcomingWarpTotal = &v
				st.HasUpcomingWarp = true
			}
			if upcomingPrice.Valid && upcomingPrice.Int64 > 0 {
				v := int(upcomingPrice.Int64)
				st.UpcomingPrice = &v
			}
			if upcomingStart.Valid {
				st.UpcomingStart = upcomingStart.Time.Format("2006-01-02")
			}
		}
	}

	out := make([]LoomStatus, 0, len(order))
	for _, id := range order {
		st := byLoom[id]
		st.Remaining = st.WarpTotal - st.TotalWoven
		if st.Remaining < 0 {
			st.Remaining = 0
		}
		st.MinEditableCapacity = st.TotalWoven
		st.CanRenew = st.HasActiveWarp && st.Remaining == 0 && st.PendingCount == 0
		st.CanActivateUpcoming = st.CanRenew && st.HasUpcomingWarp
		out = append(out, *st)
	}
	return out, nil
}

func (r *Repository) listWorkersToday() ([]WorkerToday, error) {
	today := time.Now().Format("2006-01-02")
	rows, err := r.db.Query(`
		SELECT w.id, w.name, l.loom_no, COALESCE(SUM(wp.saree_count), 0)
		FROM workers w
		LEFT JOIN worker_production wp ON wp.worker_id = w.id AND wp.production_date = ?
		LEFT JOIN looms l ON l.id = wp.loom_id
		WHERE w.admission_status = 'admitted'
		GROUP BY w.id, w.name, l.loom_no
		ORDER BY w.name, l.loom_no`, today)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byWorker := make(map[int64]*WorkerToday)
	order := []int64{}
	for rows.Next() {
		var id int64
		var name string
		var loomNo sql.NullInt64
		var count int
		if err := rows.Scan(&id, &name, &loomNo, &count); err != nil {
			return nil, err
		}
		wt, ok := byWorker[id]
		if !ok {
			wt = &WorkerToday{ID: id, Name: name, Looms: []LoomToday{}}
			byWorker[id] = wt
			order = append(order, id)
		}
		if loomNo.Valid && count > 0 {
			wt.Looms = append(wt.Looms, LoomToday{LoomNo: int(loomNo.Int64), Count: count})
			wt.TodayTotal += count
		}
	}

	out := make([]WorkerToday, 0, len(order))
	for _, id := range order {
		out = append(out, *byWorker[id])
	}
	return out, nil
}

func (r *Repository) resolveLoomID(loomNo int) (int64, error) {
	var id int64
	err := r.db.QueryRow("SELECT id FROM looms WHERE loom_no = ?", loomNo).Scan(&id)
	return id, err
}

func (r *Repository) GetLoomMonthStats(loomNo int) (monthID int64, loomID int64, warpTotal, totalWoven, maxWorkerWoven int, err error) {
	loomID, err = r.resolveLoomID(loomNo)
	if err != nil {
		return
	}
	err = r.db.QueryRow(`
		SELECT lm.id, COALESCE(lm.warp_total, 0),
			COALESCE((SELECT SUM(saree_count) FROM worker_production WHERE loom_month_id = lm.id AND loom_id = ?), 0)
		FROM loom_month lm
		WHERE lm.loom_id = ? AND lm.month_end IS NULL
		ORDER BY lm.month_start DESC LIMIT 1`, loomID, loomID).Scan(&monthID, &warpTotal, &totalWoven)
	if err != nil {
		return
	}
	_ = r.db.QueryRow(`
		SELECT COALESCE(MAX(t.worker_total), 0) FROM (
			SELECT SUM(saree_count) AS worker_total
			FROM worker_production
			WHERE loom_month_id = ? AND loom_id = ?
			GROUP BY worker_id
		) t`, monthID, loomID).Scan(&maxWorkerWoven)
	return
}

type RenewWarpResult struct {
	NewMonthID       int64 `json:"new_month_id"`
	NewCapacity      int   `json:"new_capacity,omitempty"`
	ClosedMonthID    int64 `json:"closed_month_id,omitempty"`
	PreviousWoven    int   `json:"previous_woven,omitempty"`
	PreviousCapacity int   `json:"previous_capacity,omitempty"`
	PendingRejected  int   `json:"pending_rejected"`
}

func (r *Repository) AddWarp(loomNo int, startDate time.Time, warpTotal int, price int) (*RenewWarpResult, error) {
	r.EnsureDefaultLooms()
	loomID, err := r.resolveLoomID(loomNo)
	if err != nil {
		return nil, fmt.Errorf("loom not found")
	}
	if warpTotal <= 0 {
		return nil, fmt.Errorf("warp total must be greater than 0")
	}

	var hasActive int
	_ = r.db.QueryRow(`
		SELECT COUNT(*) FROM loom_month WHERE loom_id = ? AND month_end IS NULL`, loomID).Scan(&hasActive)
	if hasActive > 0 {
		return nil, fmt.Errorf(
			"loom %d already has an active warp — schedule the upcoming warp, then activate it when the current warp is complete",
			loomNo,
		)
	}

	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`
		INSERT INTO loom_month (loom_id, month_start, warp_total) VALUES (?, ?, ?)`,
		loomID, startDate, warpTotal)
	if err != nil {
		return nil, err
	}
	monthID, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	if price <= 0 {
		price = 1
	}
	_, err = tx.Exec(`
		INSERT INTO loom_price_slab (loom_month_id, saree_from, saree_to, price)
		VALUES (?, 1, ?, ?)`, monthID, warpTotal, price)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &RenewWarpResult{NewMonthID: monthID}, nil
}

func (r *Repository) UpdateWarpCapacity(loomNo, newCapacity int) error {
	monthID, _, warpTotal, totalWoven, maxWorkerWoven, err := r.GetLoomMonthStats(loomNo)
	if err != nil {
		return fmt.Errorf("no active warp for this loom")
	}
	_ = monthID
	_ = warpTotal

	minAllowed := totalWoven
	if maxWorkerWoven > minAllowed {
		minAllowed = maxWorkerWoven
	}
	if newCapacity < minAllowed {
		return fmt.Errorf("cannot set capacity below %d (already woven on this loom)", minAllowed)
	}

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`UPDATE loom_month SET warp_total = ? WHERE id = ?`, newCapacity, monthID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		UPDATE loom_price_slab SET saree_to = ?
		WHERE loom_month_id = ? AND saree_to = (
			SELECT m FROM (SELECT MAX(saree_to) AS m FROM loom_price_slab WHERE loom_month_id = ?) t
		)`, newCapacity, monthID, monthID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *Repository) LoomWovenTotal(monthID, loomID int64) (int, error) {
	var total int
	err := r.db.QueryRow(`
		SELECT COALESCE(SUM(saree_count), 0) FROM worker_production
		WHERE loom_month_id = ? AND loom_id = ?`, monthID, loomID).Scan(&total)
	return total, err
}

func (r *Repository) WarpTotal(monthID int64) (int, error) {
	var t int
	err := r.db.QueryRow(`SELECT COALESCE(warp_total, 0) FROM loom_month WHERE id = ?`, monthID).Scan(&t)
	return t, err
}

func (r *Repository) ListPendingWorkerRegistrations() ([]PendingWorkerRegistration, error) {
	rows, err := r.db.Query(`
		SELECT w.id, u.id, u.username, w.name, w.created_at
		FROM workers w
		JOIN users u ON u.worker_id = w.id AND u.role = 'worker'
		WHERE w.admission_status = 'pending'
		ORDER BY w.created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []PendingWorkerRegistration
	for rows.Next() {
		var p PendingWorkerRegistration
		var created time.Time
		if err := rows.Scan(&p.WorkerID, &p.UserID, &p.Username, &p.Name, &created); err != nil {
			return nil, err
		}
		p.CreatedAt = created.Format("2006-01-02 15:04")
		out = append(out, p)
	}
	return out, nil
}

func (r *Repository) AdmitWorker(workerID int64) error {
	res, err := r.db.Exec(`
		UPDATE workers SET admission_status = 'admitted'
		WHERE id = ? AND admission_status = 'pending'`, workerID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("worker not found or already processed")
	}
	return nil
}

func (r *Repository) RejectWorkerRegistration(workerID int64) error {
	res, err := r.db.Exec(`
		UPDATE workers SET admission_status = 'rejected'
		WHERE id = ? AND admission_status = 'pending'`, workerID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("worker not found or already processed")
	}
	return nil
}
