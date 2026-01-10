package handlers

import (
	"database/sql"
	"net/http"
	"time"
	"fmt"

	"github.com/gin-gonic/gin"
)

func AddProduction(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			WorkerID       int    `json:"worker_id"`
			LoomNo         int    `json:"loom_no"`           // instead of loom_month_id
			SareeCount     int    `json:"saree_count"`
			ProductionDate string `json:"production_date"` // YYYY-MM-DD
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		prodDate := time.Now()
		if req.ProductionDate != "" {
			var err error
			prodDate, err = time.Parse("2006-01-02", req.ProductionDate)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date"})
				return
			}
		}

		// Get the last (open) loom_month id for the given loom_no
		var loomMonthID int
		err := db.QueryRow(`
			SELECT id 
			FROM loom_month 
			WHERE loom_id = $1 AND month_end IS NULL
			ORDER BY month_start DESC
			LIMIT 1
		`, req.LoomNo).Scan(&loomMonthID)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no open production month found for this loom"})
			return
		}

		// Get total saree count for this worker in this month
		var totalSaree int
		err = db.QueryRow(`
			SELECT COALESCE(SUM(saree_count),0)
			FROM worker_production
			WHERE worker_id=$1 AND loom_month_id=$2 and loom_id=$3
		`, req.WorkerID, loomMonthID, req.LoomNo).Scan(&totalSaree)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Get max allowed saree count from price slabs
		var maxAllowed sql.NullInt64
        err = db.QueryRow(`
        	SELECT MAX(saree_to)
        	FROM loom_price_slab
        	WHERE loom_month_id=$1
        `, loomMonthID).Scan(&maxAllowed)

        if err != nil {
        	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        	return
        }

        // If no price slab exists, consider maxAllowed as 0
        allowed := 0
        if maxAllowed.Valid {
        	allowed = int(maxAllowed.Int64)
        }

        if totalSaree+req.SareeCount > allowed {
        	remaining := allowed - totalSaree
        	c.JSON(http.StatusOK, gin.H{
        		"warning": fmt.Sprintf(
        			"Cannot add %d sarees. Only %d sarees remaining for this month",
        			req.SareeCount, remaining,
        		),
        		"remaining": remaining,
        	})
        	return
        }


		// Insert production
		_, err = db.Exec(`
			INSERT INTO worker_production (worker_id, loom_month_id, saree_count, production_date,loom_id)
			VALUES ($1, $2, $3, $4,$5)
		`, req.WorkerID, loomMonthID, req.SareeCount, prodDate,req.LoomNo)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "production recorded"})
	}
}


// func CalculateWorkerPayment(db *sql.DB) gin.HandlerFunc {
//     return func(c *gin.Context) {
//         workerID := c.Param("worker_id")
//         loomMonthID := c.Query("loom_month_id") // pass as query param

//         // Get total saree count
//         var totalSaree int
//         err := db.QueryRow(`
//             SELECT COALESCE(SUM(saree_count),0)
//             FROM worker_production
//             WHERE worker_id=$1 AND loom_month_id=$2
//         `, workerID, loomMonthID).Scan(&totalSaree)
//         if err != nil {
//             c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
//             return
//         }

//         // Find matching price slab
//         var pricePerSaree int
//         err = db.QueryRow(`
//             SELECT price
//             FROM loom_price_slab
//             WHERE loom_month_id=$1 AND $2 BETWEEN saree_from AND saree_to
//             ORDER BY saree_from DESC
//             LIMIT 1
//         `, loomMonthID, totalSaree).Scan(&pricePerSaree)

//         if err != nil {
//             c.JSON(http.StatusOK, gin.H{
//                 "worker_id": workerID,
//                 "total_saree": totalSaree,
//                 "payment": 0,
//                 "message": "No matching price slab",
//             })
//             return
//         }

//         payment := totalSaree * pricePerSaree

//         c.JSON(http.StatusOK, gin.H{
//             "worker_id":    workerID,
//             "total_saree":  totalSaree,
//             "price_per_saree": pricePerSaree,
//             "payment":      payment,
//         })
//     }
// }
