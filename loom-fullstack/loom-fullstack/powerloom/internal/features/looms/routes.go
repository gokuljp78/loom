package looms

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	platformauth "powerloom/internal/auth"
)

func Register(r *gin.RouterGroup, db *sql.DB, jwtKey string) {
	h := NewHandler(db)

	looms := r.Group("/looms")
	looms.Use(platformauth.RequireRole("manager", jwtKey))
	{
		looms.GET("", h.List)
		looms.POST("", h.Add)
		looms.PUT("/:id", h.Edit)
		looms.POST("/assign", h.Assign)
		looms.DELETE("/unassign", h.Unassign)
	}

	manager := r.Group("/manager/loom")
	manager.Use(platformauth.RequireRole("manager", jwtKey))
	{
		manager.GET("/months", h.ListMonths)
		manager.GET("/month/:loom_month_id/details", h.AllMonthsDetails)
		manager.POST("/start-month", h.StartMonth)
		manager.POST("/price-slab", h.AddPriceSlab)
		manager.GET("/price-slab/:loom_month_id", h.GetPriceSlabs)
		manager.GET("/current/:loom_no", h.GetCurrentMonth)
	}
}
