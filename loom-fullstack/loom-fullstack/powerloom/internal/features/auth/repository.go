package auth

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByUsername(username string) (int64, string, string, sql.NullInt64, error) {
	var id int64
	var hash, role string
	var workerID sql.NullInt64
	err := r.db.QueryRow(
		"SELECT id, password, role, worker_id FROM users WHERE username = ?",
		username,
	).Scan(&id, &hash, &role, &workerID)
	return id, hash, role, workerID, err
}
