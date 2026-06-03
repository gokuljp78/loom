package workers

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(name string) error {
	_, err := r.db.Exec("INSERT INTO workers (name) VALUES (?)", name)
	return err
}

func (r *Repository) List() ([]Worker, error) {
	rows, err := r.db.Query("SELECT id, name FROM workers ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Worker
	for rows.Next() {
		var w Worker
		if err := rows.Scan(&w.ID, &w.Name); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, nil
}
