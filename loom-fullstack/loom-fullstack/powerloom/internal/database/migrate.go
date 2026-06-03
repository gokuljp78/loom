package database

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func RunMigrations(db *sql.DB) {
	files := []string{"init.sql", "002_warp_total.sql", "003_production_requests.sql", "004_worker_admission.sql", "005_upcoming_warp.sql"}
	baseDirs := []string{".", "..", filepath.Join("..", "..")}

	for _, name := range files {
		var sqlBytes []byte
		var err error
		for _, dir := range baseDirs {
			p := filepath.Join(dir, "migrations", name)
			sqlBytes, err = os.ReadFile(p)
			if err == nil {
				break
			}
		}
		if err != nil {
			if name != "002_warp_total.sql" {
				log.Printf("migration %s not found: %v", name, err)
			}
			continue
		}

		if _, err := db.Exec(string(sqlBytes)); err != nil {
			msg := err.Error()
			if strings.Contains(msg, "Duplicate column") || strings.Contains(msg, "already exists") {
				log.Printf("migration %s already applied", name)
				continue
			}
			if name == "002_warp_total.sql" || name == "003_production_requests.sql" || name == "004_worker_admission.sql" || name == "005_upcoming_warp.sql" {
				log.Printf("migration %s: %v", name, err)
				continue
			}
			log.Fatalf("migration %s failed: %v", name, err)
		}
		log.Printf("migration %s applied", name)
	}
}
