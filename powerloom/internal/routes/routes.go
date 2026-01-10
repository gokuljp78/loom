package routes

import (
	"database/sql"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	// "powerloom/internal/auth"
	"powerloom/internal/handlers"
)

func Setup(db *sql.DB, jwtKey string) *gin.Engine {
	r := gin.Default()
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(config))


	const frontendPath = "../../../powerloom-frontend/dist"

    r.Static("/assets", frontendPath+"/assets")

    r.GET("/", func(c *gin.Context) {
        c.File(frontendPath + "/index.html")
    })

    // React Router support
    r.NoRoute(func(c *gin.Context) {
        c.File(frontendPath + "/index.html")
    })

	r.GET("/users", handlers.ListUsers(db))
	r.POST("/login", handlers.Login(db, jwtKey))
	r.POST("/users", handlers.CreateUser(db))
	r.PUT("/users/:id", handlers.UpdateUser(db))
	r.DELETE("/users/:id", handlers.DeleteUser(db))
	r.GET("/looms", handlers.GetLooms(db))
	r.POST("/looms", handlers.AddLoom(db))
	r.PUT("/looms/:id", handlers.EditLoom(db))
	r.POST("/looms/assign", handlers.AssignLoom(db))
	r.DELETE("/looms/unassign", handlers.UnassignLoom(db))
	r.GET("/workers", handlers.ListWorkers(db))
	r.POST("/workers", handlers.CreateWorker(db))

	worker := r.Group("/worker")
	// worker.Use(auth.RequireRole("worker", jwtKey))
	{
		worker.POST("/attendance", handlers.MarkAttendance(db))
		worker.POST("/production", handlers.MarkProduction(db))
		worker.GET("/production/:worker_id/loom-price", handlers.GetLoomAndPrice(db))
		worker.GET("/production/:worker_id/loom-price-split", handlers.GetAllLoomPriceSplit(db))
		
		// worker.GET("/workers/:worker_id/payment", handlers.CalculateWorkerPayment(db))
	}
	manager := r.Group("/manager")
{
	loom := manager.Group("/loom")
	{
		loom.GET("/months", handlers.GetLoomMonths(db))
		loom.GET("/month/:loom_month_id/details", handlers.GetAllLoomMonthsDetails(db))
		loom.POST("/start-month", handlers.StartLoomMonth(db))
		loom.POST("/price-slab", handlers.AddPriceSlab(db))
		loom.GET("/price-slab/:loom_month_id", handlers.GetPriceSlabs(db))
		loom.GET("/current/:loom_no", handlers.GetCurrentLoomMonth(db))
	}

	manager.POST("/production/add", handlers.AddProduction(db))
	manager.GET("/production/:worker_id/payment", handlers.CalculateWorkerPayment(db))}


	return r
}
