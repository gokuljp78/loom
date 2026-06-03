package users

import (
	"database/sql"
	"fmt"
	"strings"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List() ([]User, error) {
	rows, err := r.db.Query("SELECT id, username, role, worker_id FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		var workerID sql.NullInt64
		if err := rows.Scan(&u.ID, &u.Username, &u.Role, &workerID); err != nil {
			return nil, err
		}
		if workerID.Valid {
			v := workerID.Int64
			u.WorkerID = &v
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *Repository) Create(username, hash, role string, workerID *int64) error {
	_, err := r.db.Exec(
		"INSERT INTO users (username, password, role, worker_id) VALUES (?, ?, ?, ?)",
		username, hash, role, workerID,
	)
	return err
}

func (r *Repository) CreateWorkerUser(username, hash, workerName string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.Exec("INSERT INTO workers (name, admission_status) VALUES (?, 'pending')", workerName)
	if err != nil {
		return err
	}
	workerID, err := res.LastInsertId()
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		"INSERT INTO users (username, password, role, worker_id) VALUES (?, ?, 'worker', ?)",
		username, hash, workerID,
	)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) Update(id int, fields map[string]interface{}) error {
	if len(fields) == 0 {
		return fmt.Errorf("no fields to update")
	}
	sets := make([]string, 0, len(fields))
	args := make([]interface{}, 0, len(fields)+1)
	for k, v := range fields {
		sets = append(sets, k+" = ?")
		args = append(args, v)
	}
	args = append(args, id)
	query := "UPDATE users SET " + strings.Join(sets, ", ") + " WHERE id = ?"
	_, err := r.db.Exec(query, args...)
	return err
}

func (r *Repository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

// EnsureWorkerLinked creates a workers row and links it when role=worker but worker_id is missing.
func (r *Repository) EnsureWorkerLinked(userID int64, displayName string) (int64, error) {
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
		return 0, fmt.Errorf("user is not a worker account")
	}
	if workerID.Valid {
		return workerID.Int64, nil
	}

	name := strings.TrimSpace(displayName)
	if name == "" {
		name = username
	}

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
