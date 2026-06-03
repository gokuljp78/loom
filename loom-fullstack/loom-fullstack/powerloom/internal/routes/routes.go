package routes

import (
	"database/sql"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	featureauth "powerloom/internal/features/auth"
	"powerloom/internal/features/attendance"
	"powerloom/internal/features/manager"
	"powerloom/internal/features/looms"
	"powerloom/internal/features/payroll"
	"powerloom/internal/features/production"
	"powerloom/internal/features/requests"
	"powerloom/internal/features/users"
	"powerloom/internal/features/workers"
)

func Setup(db *sql.DB, jwtKey string) *gin.Engine {
	r := gin.Default()

	corsCfg := cors.DefaultConfig()
	corsCfg.AllowAllOrigins = true
	corsCfg.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(corsCfg))

	api := r.Group("/api/v1")
	featureauth.Register(api, db, jwtKey)
	users.Register(api, db, jwtKey)
	workers.Register(api, db, jwtKey)
	looms.Register(api, db, jwtKey)
	attendance.Register(api, db, jwtKey)
	production.Register(api, db, jwtKey)
	manager.Register(api, db, jwtKey)
	payroll.Register(api, db, jwtKey)
	requests.RegisterWorker(api, db, jwtKey)
	requests.RegisterManager(api, db, jwtKey)

	frontendPath := filepath.Join("..", "powerloom-frontend", "dist")
	r.Static("/assets", filepath.Join(frontendPath, "assets"))
	r.GET("/", func(c *gin.Context) {
		c.File(filepath.Join(frontendPath, "index.html"))
	})
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "route not found"})
			return
		}
		c.File(filepath.Join(frontendPath, "index.html"))
	})

	return r
}
