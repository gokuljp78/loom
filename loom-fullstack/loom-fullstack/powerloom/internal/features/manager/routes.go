package manager

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	platformauth "powerloom/internal/auth"
)

func Register(r *gin.RouterGroup, db *sql.DB, jwtKey string) {
	h := NewHandler(db)
	g := r.Group("/manager")
	g.Use(platformauth.RequireRole("manager", jwtKey))
	{
		g.GET("/dashboard", h.Dashboard)
		g.POST("/warp", h.AddWarp)
		g.POST("/warp/schedule-upcoming", h.ScheduleUpcoming)
		g.POST("/warp/activate-upcoming", h.ActivateUpcoming)
		g.PUT("/loom/:loom_no/warp-capacity", h.UpdateWarpCapacity)
		g.GET("/workers/performance", h.ListWorkersPerformance)
		g.GET("/workers/:id/performance", h.WorkerPerformanceChart)
		g.GET("/worker-registrations/pending", h.ListPendingWorkerRegistrations)
		g.POST("/worker-registrations/:id/admit", h.AdmitWorker)
		g.POST("/worker-registrations/:id/reject", h.RejectWorkerRegistration)
	}
}
