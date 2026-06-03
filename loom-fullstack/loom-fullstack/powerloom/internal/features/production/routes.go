package production

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	platformauth "powerloom/internal/auth"
)

func Register(r *gin.RouterGroup, db *sql.DB, jwtKey string) {
	h := NewHandler(db)

	worker := r.Group("/worker")
	worker.Use(platformauth.RequireAuth(jwtKey))
	{
		worker.POST("/production", h.Mark)
	}

	manager := r.Group("/manager")
	manager.Use(platformauth.RequireRole("manager", jwtKey))
	{
		manager.POST("/production/add", h.Add)
	}
}
