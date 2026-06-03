package main

import (
	"powerloom/internal/config"
	"powerloom/internal/database"
	"powerloom/internal/routes"
)

func main() {
	cfg := config.Load()
	db := database.Connect(cfg.DSN)
	defer db.Close()

	database.RunMigrations(db)

	r := routes.Setup(db, cfg.JWTKey)
	r.Run(":" + cfg.Port)
}
