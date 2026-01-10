package main

import (
	"powerloom/internal/config"
	"powerloom/internal/database"
	"powerloom/internal/routes"
)

func main() {
	cfg := config.Load()

	db := database.Connect(cfg.DBURL)
	defer db.Close()

	r := routes.Setup(db, cfg.JWTKey)
	r.Run(":" + cfg.Port)
}
