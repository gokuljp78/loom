package attendance

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	platformauth "powerloom/internal/auth"
)

func Register(r *gin.RouterGroup, db *sql.DB, jwtKey string) {
	h := NewHandler(db)
	g := r.Group("/worker")
	g.Use(platformauth.RequireRole("worker", jwtKey))
	{
		g.POST("/attendance", h.Mark)
	}
}
