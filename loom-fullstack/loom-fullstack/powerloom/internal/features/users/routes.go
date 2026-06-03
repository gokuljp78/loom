package users

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	platformauth "powerloom/internal/auth"
)

func Register(r *gin.RouterGroup, db *sql.DB, jwtKey string) {
	h := NewHandler(db)
	g := r.Group("/users")
	g.Use(platformauth.RequireRole("manager", jwtKey))
	{
		g.GET("", h.List)
		g.POST("", h.Create)
		g.PUT("/:id", h.Update)
		g.DELETE("/:id", h.Delete)
	}
}
