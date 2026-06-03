package payroll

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
		worker.GET("/production/:worker_id/loom-price", h.GetLoomAndPrice)
		worker.GET("/production/:worker_id/loom-price-split", h.GetPriceSplit)
	}

	workerRole := r.Group("/worker")
	workerRole.Use(platformauth.RequireRole("worker", jwtKey))
	{
		workerRole.GET("/earnings", h.GetMyEarnings)
	}

	manager := r.Group("/manager")
	manager.Use(platformauth.RequireRole("manager", jwtKey))
	{
		manager.GET("/production/:worker_id/payment", h.CalculatePayment)
	}
}
