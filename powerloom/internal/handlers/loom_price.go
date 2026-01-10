package handlers

import (
	"database/sql"
	"net/http"
	"time"
	// "fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

func StartLoomMonth(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			LoomNo    int       `json:"loom_no"`
			StartDate string `json:"month_start"` // accept "YYYY-MM-DD"
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		parsedDate, err := time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid date format. Use YYYY-MM-DD",
			})
			return
		}

		tx, err := db.Begin()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer tx.Rollback()

		// 1️⃣ Close previous month for this loom
		_, _ = tx.Exec(`
			UPDATE loom_month
			SET month_end = $1
			WHERE loom_id = $2 AND month_end IS NULL
		`,  parsedDate, req.LoomNo)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// 2️⃣ Insert new loom month
		var newID int64
		err = tx.QueryRow(`
			INSERT INTO loom_month (loom_id, month_start)
			VALUES ($1, $2)
			RETURNING id
		`, req.LoomNo, parsedDate).Scan(&newID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if err := tx.Commit(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"id": newID})
	}
}
// func StartLoomMonth(db *sql.DB) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		var req struct {
// 			LoomNo     int    `json:"loom_no"`
// 			MonthStart string `json:"month_start"` // accept "YYYY-MM-DD"
// 		}

// 		if err := c.ShouldBindJSON(&req); err != nil {
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
// 			return
// 		}

// 		// Parse date
// 		monthStart, err := time.Parse("2006-01-02", req.MonthStart)
// 		if err != nil {
// 			fmt.Println("Date parse error:", err)
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
// 			return
// 		}

// 		// Begin transaction
// 		tx, err := db.Begin()
// 		if err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start transaction"})
// 			return
// 		}

// 		// Close previous open month (if exists)
// 		_, err = tx.Exec(`
// 			UPDATE loom_month
// 			SET month_end = $1
// 			WHERE loom_no = $2 AND month_end IS NULL
// 		`, monthStart.AddDate(0, 0, -1), req.LoomNo)
// 		if err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 			return
// 		}

// 		// Create new month
// 		var monthID int
// 		err = tx.QueryRow(`
// 			INSERT INTO loom_month (loom_no, month_start)
// 			VALUES ($1, $2)
// 			RETURNING id
// 		`, req.LoomNo, monthStart).Scan(&monthID)
// 		if err != nil {
// 			tx.Rollback()
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 			return
// 		}

// 		if err := tx.Commit(); err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit transaction"})
// 			return
// 		}

// 		c.JSON(http.StatusCreated, gin.H{
// 			"message":  "loom month started",
// 			"month_id": monthID,
// 		})
// 	}
// }



// ============================
// 2️⃣ ADD PRICE SLAB
// ============================
func AddPriceSlab(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			LoomMonthID int `json:"loom_month_id"`
			From        int `json:"saree_from"`
			To          int `json:"saree_to"`
			Price       int `json:"price"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		_, err := db.Exec(`
			INSERT INTO loom_price_slab (loom_month_id, saree_from, saree_to, price)
			VALUES ($1, $2, $3, $4)
		`, req.LoomMonthID, req.From, req.To, req.Price)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "price slab added"})
	}
}


// ============================
// 3️⃣ VIEW CURRENT MONTH DETAILS
// ============================
func GetCurrentLoomMonth(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		loomNo := c.Param("loom_no")

		rows, err := db.Query(`
			SELECT lm.id, lm.month_start, lps.saree_from, lps.saree_to, lps.price
			FROM loom_month lm
			LEFT JOIN loom_price_slab lps ON lm.id = lps.loom_month_id
			WHERE lm.loom_id = $1 AND lm.month_end IS NULL
			ORDER BY lps.saree_from
		`, loomNo)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var result []gin.H
		for rows.Next() {
			var id int
			var start time.Time
			var from, to, price sql.NullInt64

			rows.Scan(&id, &start, &from, &to, &price)

			result = append(result, gin.H{
				"month_id":    id,
				"month_start": start,
				"saree_from":  from.Int64,
				"saree_to":    to.Int64,
				"price":       price.Int64,
			})
		}

		c.JSON(http.StatusOK, gin.H{"data": result})
	}
}
func GetPriceSlabs(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		loomMonthID, err := strconv.Atoi(c.Param("loom_month_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid loom_month_id"})
			return
		}

		rows, err := db.Query(`
			SELECT saree_from, saree_to, price
			FROM loom_price_slab
			WHERE loom_month_id=$1
			ORDER BY saree_from
		`, loomMonthID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var slabs []gin.H
		for rows.Next() {
			var from, to int
			var price float64
			rows.Scan(&from, &to, &price)

			slabs = append(slabs, gin.H{
				"from":  from,
				"to":    to,
				"price": price,
			})
		}

		c.JSON(http.StatusOK, slabs)
	}
}
func GetAllLoomMonthsDetails(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1️⃣ Get all loom months with total sarees
		rows, err := db.Query(`
			SELECT
				lm.id,
				lm.loom_id,
				TO_CHAR(lm.month_start, 'YYYY-MM') AS month,
				lm.month_start,
				lm.month_end,
				COALESCE(SUM(wp.saree_count),0) AS total_sarees
			FROM loom_month lm
			LEFT JOIN worker_production wp
				ON wp.loom_month_id = lm.id
			GROUP BY lm.id
			ORDER BY lm.loom_id, lm.month_start
		`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		type LoomMonth struct {
			ID          int64      `json:"id"`
			LoomNo      int        `json:"loom_no"`
			Month       string     `json:"month"`
			StartDate   time.Time  `json:"start_date"`
			EndDate     *time.Time `json:"end_date"`
			TotalSarees int64      `json:"total_sarees"`
			PriceSlabs  []struct {
				ID    int64 `json:"id"`
				From  int   `json:"from"`
				To    int   `json:"to"`
				Price int   `json:"price"`
			} `json:"price_slabs"`
		}

		var loomMonths []LoomMonth

		for rows.Next() {
			var lm LoomMonth
			var endDate sql.NullTime

			if err := rows.Scan(&lm.ID, &lm.LoomNo, &lm.Month, &lm.StartDate, &endDate, &lm.TotalSarees); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			if endDate.Valid {
				lm.EndDate = &endDate.Time
			}

			// 2️⃣ Get price slabs for this loom month
			slabRows, err := db.Query(`
				SELECT id, saree_from, saree_to, price
				FROM loom_price_slab
				WHERE loom_month_id = $1
				ORDER BY saree_from
			`, lm.ID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			for slabRows.Next() {
				var s struct {
					ID    int64 `json:"id"`
					From  int   `json:"from"`
					To    int   `json:"to"`
					Price int   `json:"price"`
				}
				if err := slabRows.Scan(&s.ID, &s.From, &s.To, &s.Price); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
				lm.PriceSlabs = append(lm.PriceSlabs, s)
			}
			slabRows.Close()

			loomMonths = append(loomMonths, lm)
		}

		c.JSON(http.StatusOK, loomMonths)
	}
}
