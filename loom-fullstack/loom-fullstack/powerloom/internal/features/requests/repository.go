package requests

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) resolveLoomID(loomNo int) (int64, error) {
	var id int64
	err := r.db.QueryRow("SELECT id FROM looms WHERE loom_no = ?", loomNo).Scan(&id)
	return id, err
}

func (r *Repository) CreatePending(workerID int64, loomNo, sareeCount int, prodDate string) (int64, error) {
	if err := r.CheckLoomCapacity(loomNo, sareeCount); err != nil {
		return 0, err
	}
	loomID, err := r.resolveLoomID(loomNo)
	if err != nil {
		return 0, fmt.Errorf("loom not found")
	}
	res, err := r.db.Exec(`
		INSERT INTO production_requests (worker_id, loom_id, loom_no, saree_count, production_date, status)
		VALUES (?, ?, ?, ?, STR_TO_DATE(?, '%Y-%m-%d'), 'pending')`,
		workerID, loomID, loomNo, sareeCount, normalizeDate(prodDate))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repository) ListByWorker(workerID int64) ([]ProductionRequest, error) {
	return r.query(`
		SELECT pr.id, pr.worker_id, w.name, pr.loom_no, pr.saree_count,
			DATE_FORMAT(pr.production_date, '%Y-%m-%d'),
			pr.status, pr.manager_remarks, pr.reviewed_at, pr.created_at
		FROM production_requests pr
		JOIN workers w ON w.id = pr.worker_id
		WHERE pr.worker_id = ?
		ORDER BY pr.created_at DESC`, workerID)
}

func (r *Repository) ListPending() ([]ProductionRequest, error) {
	return r.query(`
		SELECT pr.id, pr.worker_id, w.name, pr.loom_no, pr.saree_count,
			DATE_FORMAT(pr.production_date, '%Y-%m-%d'),
			pr.status, pr.manager_remarks, pr.reviewed_at, pr.created_at
		FROM production_requests pr
		JOIN workers w ON w.id = pr.worker_id
		WHERE pr.status = 'pending'
		ORDER BY pr.created_at ASC`)
}

func (r *Repository) GetByID(id int64) (*ProductionRequest, error) {
	rows, err := r.query(`
		SELECT pr.id, pr.worker_id, w.name, pr.loom_no, pr.saree_count,
			DATE_FORMAT(pr.production_date, '%Y-%m-%d'),
			pr.status, pr.manager_remarks, pr.reviewed_at, pr.created_at
		FROM production_requests pr
		JOIN workers w ON w.id = pr.worker_id
		WHERE pr.id = ?`, id)
	if err != nil || len(rows) == 0 {
		return nil, fmt.Errorf("request not found")
	}
	return &rows[0], nil
}

func (r *Repository) WorkerIDFromUser(userID interface{}) (int64, error) {
	var role string
	var workerID sql.NullInt64
	var username string
	err := r.db.QueryRow(
		"SELECT username, role, worker_id FROM users WHERE id = ?", userID,
	).Scan(&username, &role, &workerID)
	if err != nil {
		return 0, fmt.Errorf("user not found")
	}
	if role != "worker" {
		return 0, fmt.Errorf("this account is not a worker — log in with a worker account or register at /register")
	}
	if workerID.Valid {
		return workerID.Int64, nil
	}

	name := username
	res, err := r.db.Exec("INSERT INTO workers (name, admission_status) VALUES (?, 'admitted')", name)
	if err != nil {
		return 0, err
	}
	wid, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	_, err = r.db.Exec("UPDATE users SET worker_id = ? WHERE id = ?", wid, userID)
	return wid, err
}

func (r *Repository) WorkerAdmissionStatus(workerID int64) (string, error) {
	var status string
	err := r.db.QueryRow(
		"SELECT admission_status FROM workers WHERE id = ?", workerID,
	).Scan(&status)
	if err != nil {
		return "", err
	}
	return status, nil
}

func (r *Repository) RequireAdmitted(workerID int64) error {
	status, err := r.WorkerAdmissionStatus(workerID)
	if err != nil {
		return fmt.Errorf("worker profile not found")
	}
	switch status {
	case "admitted":
		return nil
	case "pending":
		return fmt.Errorf("your account is pending manager approval — you cannot submit counts until admitted")
	case "rejected":
		return fmt.Errorf("your registration was not approved — contact the manager")
	default:
		return fmt.Errorf("your account is not approved for production submissions")
	}
}

func (r *Repository) query(base string, args ...interface{}) ([]ProductionRequest, error) {
	var rows *sql.Rows
	var err error
	if len(args) == 0 {
		rows, err = r.db.Query(base)
	} else {
		rows, err = r.db.Query(base, args...)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProductionRequest
	for rows.Next() {
		var pr ProductionRequest
		var remarks sql.NullString
		var reviewed sql.NullTime
		if err := rows.Scan(&pr.ID, &pr.WorkerID, &pr.WorkerName, &pr.LoomNo, &pr.SareeCount,
			&pr.ProductionDate, &pr.Status, &remarks, &reviewed, &pr.CreatedAt); err != nil {
			return nil, err
		}
		if remarks.Valid {
			pr.ManagerRemarks = &remarks.String
		}
		if reviewed.Valid {
			pr.ReviewedAt = &reviewed.Time
		}
		pr.ProductionDate = normalizeDate(pr.ProductionDate)
		out = append(out, pr)
	}
	return out, nil
}

func (r *Repository) Reject(id int64, remarks string) error {
	_, err := r.db.Exec(`
		UPDATE production_requests
		SET status = 'rejected', manager_remarks = ?, reviewed_at = NOW()
		WHERE id = ? AND status = 'pending'`, remarks, id)
	return err
}

func (r *Repository) MarkApproved(id int64) error {
	_, err := r.db.Exec(`
		UPDATE production_requests
		SET status = 'approved', reviewed_at = NOW()
		WHERE id = ? AND status = 'pending'`, id)
	return err
}

func (r *Repository) GetLoomMonthStats(loomNo int) (monthID, loomID int64, totalWoven, warpTotal int, err error) {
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
	return
}

func (r *Repository) ApproveAndRecord(pr *ProductionRequest) error {
	monthID, loomID, totalWoven, warpTotal, err := r.GetLoomMonthStats(pr.LoomNo)
	if err != nil {
		return fmt.Errorf("no active warp on this loom")
	}
	if warpTotal <= 0 {
		return fmt.Errorf("loom warp capacity not set")
	}
	var pending int
	_ = r.db.QueryRow(`
		SELECT COALESCE(SUM(saree_count), 0) FROM production_requests
		WHERE loom_id = ? AND status = 'pending' AND id <> ?`, loomID, pr.ID).Scan(&pending)

	remaining := warpTotal - totalWoven - pending
	if pr.SareeCount > remaining {
		if remaining <= 0 {
			return fmt.Errorf("exceeds warp capacity: no remaining space on this loom")
		}
		return fmt.Errorf("exceeds warp capacity: only %d remaining", remaining)
	}

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var prodDate string
	err = tx.QueryRow(`
		SELECT DATE_FORMAT(production_date, '%Y-%m-%d')
		FROM production_requests WHERE id = ? AND status = 'pending'`, pr.ID).Scan(&prodDate)
	if err != nil {
		return fmt.Errorf("request not found or already processed")
	}
	prodDate = normalizeDate(prodDate)

	res, err := tx.Exec(`
		UPDATE production_requests SET status = 'approved', reviewed_at = NOW()
		WHERE id = ? AND status = 'pending'`, pr.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("request already processed")
	}

	_, err = tx.Exec(`
		INSERT INTO worker_production (worker_id, loom_month_id, saree_count, production_date, loom_id)
		VALUES (?, ?, ?, STR_TO_DATE(?, '%Y-%m-%d'), ?)`,
		pr.WorkerID, monthID, pr.SareeCount, prodDate, loomID)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) ParseProdDate(s string) string {
	return normalizeDate(s)
}

// normalizeDate converts API/DB date values to MySQL DATE format (YYYY-MM-DD).
func normalizeDate(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Now().Format("2006-01-02")
	}
	if i := strings.Index(s, "T"); i > 0 {
		return s[:i]
	}
	if len(s) >= 10 {
		if t, err := time.Parse("2006-01-02", s[:10]); err == nil {
			return t.Format("2006-01-02")
		}
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05Z07:00"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return s
}
