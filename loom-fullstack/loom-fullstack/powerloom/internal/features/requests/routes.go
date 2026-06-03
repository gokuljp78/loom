package requests

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	platformauth "powerloom/internal/auth"
)

func RegisterWorker(r *gin.RouterGroup, db *sql.DB, jwtKey string) {
	h := NewHandler(db)
	g := r.Group("/worker")
	g.Use(platformauth.RequireRole("worker", jwtKey))
	{
		g.GET("/status", h.MyStatus)
		g.GET("/looms/availability", h.ListLoomAvailability)
		g.POST("/production/request", h.Submit)
		g.GET("/production/requests", h.MyRequests)
	}
}

func RegisterManager(r *gin.RouterGroup, db *sql.DB, jwtKey string) {
	h := NewHandler(db)
	g := r.Group("/manager")
	g.Use(platformauth.RequireRole("manager", jwtKey))
	{
		g.GET("/production/requests", h.ListPending)
		g.POST("/production/requests/:id/approve", h.Approve)
		g.POST("/production/requests/:id/reject", h.Reject)
	}
}
