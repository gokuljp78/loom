package handlers

import (
	"database/sql"
	"net/http"
	"fmt"
	"github.com/gin-gonic/gin"
	"time"
)

func CalculateWorkerPayment(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		workerID := c.Param("worker_id")
		loomMonthID := c.Query("loom_month_id")

		type LoomPayment struct {
			LoomNo           int `json:"loom_no"`
			TotalSaree       int `json:"total_saree"`
			PricePerSaree    int `json:"price_per_saree"`
			Payment          int `json:"payment"`
		}

		// Step 1: Get saree count per loom
		rows, err := db.Query(`
			SELECT loom_no, COALESCE(SUM(saree_count), 0) AS total_saree
			FROM worker_production
			WHERE worker_id = $1 AND loom_month_id = $2
			GROUP BY loom_no
			ORDER BY loom_no
		`, workerID, loomMonthID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var result []LoomPayment
		grandTotal := 0

		// Step 2: For each loom, find price slab & calculate payment
		for rows.Next() {
			var lp LoomPayment

			err := rows.Scan(&lp.LoomNo, &lp.TotalSaree)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			err = db.QueryRow(`
				SELECT price
				FROM loom_price_slab
				WHERE loom_month_id = $1
				  AND $2 BETWEEN saree_from AND saree_to
				ORDER BY saree_from DESC
				LIMIT 1
			`, loomMonthID, lp.TotalSaree).Scan(&lp.PricePerSaree)

			if err != nil {
				// No slab found → zero payment
				lp.PricePerSaree = 0
				lp.Payment = 0
			} else {
				lp.Payment = lp.TotalSaree * lp.PricePerSaree
			}

			grandTotal += lp.Payment
			result = append(result, lp)
		}

		// Step 3: Response
		c.JSON(http.StatusOK, gin.H{
			"worker_id":   workerID,
			"loom_month": loomMonthID,
			"loom_wise":  result,
			"total_payment": grandTotal,
		})
	}
}
func GetLoomAndPrice(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {

		workerID := c.Param("worker_id")

		type Result struct {
			LoomNo      int `json:"loom_no"`
			LoomMonthID int `json:"loom_month_id"`
			TotalSaree  int `json:"total_saree"`
			Price       int `json:"price_per_saree"`
		}

		rows, err := db.Query(`
			SELECT lm.loom_no, wp.loom_month_id, SUM(wp.saree_count)
			FROM worker_production wp
			JOIN loom_month lm ON lm.id = wp.loom_month_id
			WHERE wp.worker_id = $1
			GROUP BY lm.loom_no, wp.loom_month_id
			ORDER BY lm.loom_no
		`, workerID)

		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var result []Result

		for rows.Next() {
			var r Result
			rows.Scan(&r.LoomNo, &r.LoomMonthID, &r.TotalSaree)

			db.QueryRow(`
				SELECT price
				FROM loom_price_slab
				WHERE loom_month_id = $1
				  AND $2 BETWEEN saree_from AND saree_to
				LIMIT 1
			`, r.LoomMonthID, r.TotalSaree).Scan(&r.Price)

			result = append(result, r)
		}

		c.JSON(200, result)
	}
}
func GetAllLoomPriceSplit(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {

		workerID := c.Param("worker_id")

		type Slab struct {
			Range  string `json:"range"`
			Count  int    `json:"count"`
			Price  int    `json:"price"`
			Amount int    `json:"amount"`
		}

		type LoomResult struct {
	LoomNo      int        `json:"loom_id"`
	LoomMonthID int        `json:"loom_month_id"`
	MonthStart  time.Time  `json:"month_start"`
	MonthEnd    *time.Time `json:"month_end"` // pointer because it can be NULL
	TotalSaree  int        `json:"total_saree"`
	Slabs       []Slab     `json:"slab_breakup"`
	TotalAmount int        `json:"total_amount"`
}

		// 1️⃣ Get all loom_months & total sarees for this worker
		rows, err := db.Query(`
			SELECT 
    lm.id,
    lm.loom_id,
    lm.month_start,
    lm.month_end,
    SUM(wp.saree_count)
FROM worker_production wp
JOIN loom_month lm ON lm.id = wp.loom_month_id
WHERE wp.worker_id = $1
GROUP BY lm.id, lm.loom_id, lm.month_start, lm.month_end
ORDER BY lm.loom_id;
		`, workerID)

		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var response []LoomResult

		for rows.Next() {
	var r LoomResult
	err := rows.Scan(
		&r.LoomMonthID,
		&r.LoomNo,
		&r.MonthStart,
		&r.MonthEnd,
		&r.TotalSaree,
	)
	if err != nil {
		continue
	}
			// 2️⃣ Fetch slabs for this loom_month
			slabRows, err := db.Query(`
				SELECT saree_from, saree_to, price
				FROM loom_price_slab
				WHERE loom_month_id = $1
				ORDER BY saree_from
			`, r.LoomMonthID)

			if err != nil {
				continue
			}

			remaining := r.TotalSaree

			for slabRows.Next() && remaining > 0 {
				var from, to, price int
				slabRows.Scan(&from, &to, &price)

				slabSize := to - from + 1
				count := slabSize
				if remaining < slabSize {
					count = remaining
				}

				amount := count * price
				remaining -= count
				r.TotalAmount += amount

				r.Slabs = append(r.Slabs, Slab{
					Range:  fmt.Sprintf("%d-%d", from, to),
					Count:  count,
					Price:  price,
					Amount: amount,
				})
			}
			slabRows.Close()

			response = append(response, r)
		}

		c.JSON(200, response)
	}
}
