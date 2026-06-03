package manager

import (
	"database/sql"
	"fmt"
	"time"
)

func (r *Repository) ScheduleUpcoming(loomNo int, startDate time.Time, warpTotal, price int) error {
	r.EnsureDefaultLooms()
	if warpTotal <= 0 {
		return fmt.Errorf("upcoming warp capacity must be greater than 0")
	}
	loomID, err := r.resolveLoomID(loomNo)
	if err != nil {
		return fmt.Errorf("loom not found")
	}

	var monthID int64
	err = r.db.QueryRow(`
		SELECT lm.id FROM loom_month lm
		WHERE lm.loom_id = ? AND lm.month_end IS NULL
		ORDER BY lm.month_start DESC LIMIT 1`, loomID).Scan(&monthID)
	if err != nil {
		return fmt.Errorf("loom %d has no active warp — start the first warp before scheduling the next one", loomNo)
	}

	if price <= 0 {
		price = 1
	}
	_, err = r.db.Exec(`
		UPDATE loom_month
		SET upcoming_warp_total = ?, upcoming_price = ?, upcoming_start = ?
		WHERE id = ?`, warpTotal, price, startDate, monthID)
	return err
}

func (r *Repository) ActivateUpcoming(loomNo int) (*RenewWarpResult, error) {
	r.EnsureDefaultLooms()
	loomID, err := r.resolveLoomID(loomNo)
	if err != nil {
		return nil, fmt.Errorf("loom not found")
	}

	var upcomingTotal, upcomingPrice sql.NullInt64
	var upcomingStart sql.NullTime
	var monthID int64
	var prevCap, prevWoven int

	err = r.db.QueryRow(`
		SELECT lm.id, COALESCE(lm.warp_total, 0),
			COALESCE((SELECT SUM(wp.saree_count) FROM worker_production wp
				WHERE wp.loom_month_id = lm.id AND wp.loom_id = ?), 0),
			lm.upcoming_warp_total, lm.upcoming_price, lm.upcoming_start
		FROM loom_month lm
		WHERE lm.loom_id = ? AND lm.month_end IS NULL
		ORDER BY lm.month_start DESC LIMIT 1`,
		loomID, loomID).Scan(&monthID, &prevCap, &prevWoven, &upcomingTotal, &upcomingPrice, &upcomingStart)
	if err != nil {
		return nil, fmt.Errorf("no active warp on loom %d", loomNo)
	}
	if !upcomingTotal.Valid || upcomingTotal.Int64 <= 0 {
		return nil, fmt.Errorf("no upcoming warp scheduled for loom %d — schedule the next warp first", loomNo)
	}

	start := time.Now()
	if upcomingStart.Valid {
		start = upcomingStart.Time
	}
	price := 1
	if upcomingPrice.Valid && upcomingPrice.Int64 > 0 {
		price = int(upcomingPrice.Int64)
	}

	return r.closeAndStartWarp(loomNo, loomID, monthID, prevCap, prevWoven, start, int(upcomingTotal.Int64), price)
}

func (r *Repository) closeAndStartWarp(
	loomNo int, loomID, closedMonthID int64, prevCap, prevWoven int,
	startDate time.Time, warpTotal, price int,
) (*RenewWarpResult, error) {
	if warpTotal <= 0 {
		return nil, fmt.Errorf("warp total must be greater than 0")
	}

	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	result := &RenewWarpResult{
		ClosedMonthID:    closedMonthID,
		PreviousCapacity: prevCap,
		PreviousWoven:    prevWoven,
	}

	if prevCap <= 0 {
		return nil, fmt.Errorf("current warp has no capacity set")
	}
	if prevWoven < prevCap {
		remaining := prevCap - prevWoven
		return nil, fmt.Errorf(
			"complete the current warp first — loom %d has %d/%d woven (%d remaining)",
			loomNo, prevWoven, prevCap, remaining,
		)
	}

	var pending int
	_ = tx.QueryRow(`
		SELECT COALESCE(SUM(saree_count), 0) FROM production_requests
		WHERE loom_id = ? AND status = 'pending'`, loomID).Scan(&pending)
	if pending > 0 {
		return nil, fmt.Errorf(
			"approve or reject %d pending sarees on loom %d before activating the next warp",
			pending, loomNo,
		)
	}

	_, err = tx.Exec(`
		UPDATE loom_month SET month_end = ?, upcoming_warp_total = NULL, upcoming_price = NULL, upcoming_start = NULL
		WHERE id = ?`, startDate, closedMonthID)
	if err != nil {
		return nil, err
	}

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
	result.NewMonthID = monthID
	result.NewCapacity = warpTotal

	if price <= 0 {
		price = 1
	}
	_, err = tx.Exec(`
		INSERT INTO loom_price_slab (loom_month_id, saree_from, saree_to, price)
		VALUES (?, 1, ?, ?)`, monthID, warpTotal, price)
	if err != nil {
		return nil, err
	}

	return result, tx.Commit()
}
