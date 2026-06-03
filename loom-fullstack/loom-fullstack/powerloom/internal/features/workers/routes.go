package workers

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	platformauth "powerloom/internal/auth"
)

func Register(r *gin.RouterGroup, db *sql.DB, jwtKey string) {
	h := NewHandler(db)
	g := r.Group("/workers")
	g.Use(platformauth.RequireRole("manager", jwtKey))
	{
		g.GET("", h.List)
		g.POST("", h.Create)
	}
}
