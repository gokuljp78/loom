package looms

import (
	"database/sql"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) AddLoom(loomNo int) error {
	_, err := r.db.Exec("INSERT INTO looms (loom_no) VALUES (?)", loomNo)
	return err
}

func (r *Repository) ListLooms() ([]Loom, error) {
	rows, err := r.db.Query(`
		SELECT l.id, l.loom_no, wl.worker_id
		FROM looms l
		LEFT JOIN worker_looms wl ON l.id = wl.loom_id
		ORDER BY l.loom_no`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Loom
	for rows.Next() {
		var l Loom
		var workerID sql.NullInt64
		if err := rows.Scan(&l.ID, &l.LoomNo, &workerID); err != nil {
			return nil, err
		}
		if workerID.Valid {
			v := workerID.Int64
			l.WorkerID = &v
		}
		out = append(out, l)
	}
	return out, nil
}

func (r *Repository) EditLoom(id, loomNo int) error {
	_, err := r.db.Exec("UPDATE looms SET loom_no = ? WHERE id = ?", loomNo, id)
	return err
}

func (r *Repository) Assign(workerID, loomID int64) error {
	_, err := r.db.Exec(
		"INSERT IGNORE INTO worker_looms (worker_id, loom_id) VALUES (?, ?)",
		workerID, loomID,
	)
	return err
}

func (r *Repository) Unassign(workerID, loomID int) error {
	_, err := r.db.Exec(
		"DELETE FROM worker_looms WHERE worker_id = ? AND loom_id = ?",
		workerID, loomID,
	)
	return err
}

func (r *Repository) ResolveLoomID(loomNo int) (int64, error) {
	var id int64
	err := r.db.QueryRow("SELECT id FROM looms WHERE loom_no = ?", loomNo).Scan(&id)
	return id, err
}

func (r *Repository) StartMonth(loomNo int, startDate time.Time) (int64, error) {
	loomID, err := r.ResolveLoomID(loomNo)
	if err != nil {
		return 0, err
	}
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		UPDATE loom_month SET month_end = ? WHERE loom_id = ? AND month_end IS NULL`,
		startDate, loomID,
	)
	if err != nil {
		return 0, err
	}

	res, err := tx.Exec(
		"INSERT INTO loom_month (loom_id, month_start) VALUES (?, ?)",
		loomID, startDate,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

func (r *Repository) AddPriceSlab(monthID, from, to, price int) error {
	_, err := r.db.Exec(`
		INSERT INTO loom_price_slab (loom_month_id, saree_from, saree_to, price)
		VALUES (?, ?, ?, ?)`, monthID, from, to, price)
	return err
}

func (r *Repository) GetPriceSlabs(monthID int) ([]map[string]interface{}, error) {
	rows, err := r.db.Query(`
		SELECT saree_from, saree_to, price FROM loom_price_slab
		WHERE loom_month_id = ? ORDER BY saree_from`, monthID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var slabs []map[string]interface{}
	for rows.Next() {
		var from, to int
		var price float64
		if err := rows.Scan(&from, &to, &price); err != nil {
			return nil, err
		}
		slabs = append(slabs, map[string]interface{}{"from": from, "to": to, "price": price})
	}
	return slabs, nil
}

func (r *Repository) GetCurrentMonth(loomNo int) ([]map[string]interface{}, error) {
	loomID, err := r.ResolveLoomID(loomNo)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(`
		SELECT lm.id, lm.month_start, lps.saree_from, lps.saree_to, lps.price
		FROM loom_month lm
		LEFT JOIN loom_price_slab lps ON lm.id = lps.loom_month_id
		WHERE lm.loom_id = ? AND lm.month_end IS NULL
		ORDER BY lps.saree_from`, loomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []map[string]interface{}
	for rows.Next() {
		var id int
		var start time.Time
		var from, to, price sql.NullInt64
		if err := rows.Scan(&id, &start, &from, &to, &price); err != nil {
			return nil, err
		}
		result = append(result, map[string]interface{}{
			"month_id": id, "month_start": start,
			"saree_from": from.Int64, "saree_to": to.Int64, "price": price.Int64,
		})
	}
	return result, nil
}

func (r *Repository) ListMonths() ([]LoomMonthSummary, error) {
	rows, err := r.db.Query(`
		SELECT lm.id, l.loom_no,
			DATE_FORMAT(lm.month_start, '%Y-%m') AS month,
			lm.month_start, lm.month_end,
			COALESCE(SUM(wp.saree_count), 0) AS total_sarees
		FROM loom_month lm
		JOIN looms l ON l.id = lm.loom_id
		LEFT JOIN worker_production wp ON wp.loom_month_id = lm.id
		GROUP BY lm.id, l.loom_no, lm.month_start, lm.month_end
		ORDER BY l.loom_no, lm.month_start`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LoomMonthSummary
	for rows.Next() {
		var lm LoomMonthSummary
		var endDate sql.NullTime
		if err := rows.Scan(&lm.ID, &lm.LoomNo, &lm.Month, &lm.StartDate, &endDate, &lm.TotalSarees); err != nil {
			return nil, err
		}
		if endDate.Valid {
			lm.EndDate = &endDate.Time
		}
		out = append(out, lm)
	}
	return out, nil
}

func (r *Repository) AllMonthsDetails() ([]LoomMonthDetail, error) {
	rows, err := r.db.Query(`
		SELECT lm.id, l.loom_no,
			DATE_FORMAT(lm.month_start, '%Y-%m') AS month,
			lm.month_start, lm.month_end,
			COALESCE(SUM(wp.saree_count), 0)
		FROM loom_month lm
		JOIN looms l ON l.id = lm.loom_id
		LEFT JOIN worker_production wp ON wp.loom_month_id = lm.id
		GROUP BY lm.id, l.loom_no, lm.month_start, lm.month_end
		ORDER BY l.loom_no, lm.month_start`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LoomMonthDetail
	for rows.Next() {
		var lm LoomMonthDetail
		var endDate sql.NullTime
		if err := rows.Scan(&lm.ID, &lm.LoomNo, &lm.Month, &lm.StartDate, &endDate, &lm.TotalSarees); err != nil {
			return nil, err
		}
		if endDate.Valid {
			lm.EndDate = &endDate.Time
		}
		slabRows, err := r.db.Query(`
			SELECT id, saree_from, saree_to, price FROM loom_price_slab
			WHERE loom_month_id = ? ORDER BY saree_from`, lm.ID)
		if err != nil {
			return nil, err
		}
		for slabRows.Next() {
			var s PriceSlab
			if err := slabRows.Scan(&s.ID, &s.From, &s.To, &s.Price); err != nil {
				slabRows.Close()
				return nil, err
			}
			lm.PriceSlabs = append(lm.PriceSlabs, s)
		}
		slabRows.Close()
		out = append(out, lm)
	}
	return out, nil
}

func (r *Repository) OpenMonthIDByLoomNo(loomNo int) (int, int64, error) {
	loomID, err := r.ResolveLoomID(loomNo)
	if err != nil {
		return 0, 0, err
	}
	var monthID int
	err = r.db.QueryRow(`
		SELECT id FROM loom_month WHERE loom_id = ? AND month_end IS NULL
		ORDER BY month_start DESC LIMIT 1`, loomID).Scan(&monthID)
	return monthID, loomID, err
}
