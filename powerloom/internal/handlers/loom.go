package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	
	"powerloom/internal/models"
	"github.com/gin-gonic/gin"
)

// Loom struct
type Loom struct {
	ID       int64  `json:"id"`
	LoomNo   int    `json:"loom_no"`
	WorkerID *int64 `json:"worker_id"` // nullable
}

// AddLoom adds a new loom (1-6)
func AddLoom(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			LoomNo int `json:"loom_no" binding:"required,min=1,max=6"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid loom number (1-6)"})
			return
		}

		_, err := db.Exec("INSERT INTO looms (loom_no) VALUES ($1)", req.LoomNo)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "loom added successfully"})
	}
}

// GetLooms returns all looms with assigned workers
func GetLooms(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(`
			SELECT l.id, l.loom_no, wl.worker_id
			FROM looms l
			LEFT JOIN worker_looms wl ON l.id = wl.loom_id
		`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch looms"})
			return
		}
		defer rows.Close()

		var looms []Loom
		for rows.Next() {
			var l Loom
			if err := rows.Scan(&l.ID, &l.LoomNo, &l.WorkerID); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read loom data"})
				return
			}
			looms = append(looms, l)
		}

		c.JSON(http.StatusOK, gin.H{"looms": looms})
	}
}

// EditLoom updates the loom number
func EditLoom(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		loomID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid loom ID"})
			return
		}

		var req struct {
			LoomNo int `json:"loom_no" binding:"required,min=1,max=6"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid loom number (1-6)"})
			return
		}

		_, err = db.Exec("UPDATE looms SET loom_no=$1 WHERE id=$2", req.LoomNo, loomID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update loom"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "loom updated successfully"})
	}
}

// AssignLoom assigns a loom to a worker
func AssignLoom(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			WorkerID int64 `json:"worker_id" binding:"required"`
			LoomID   int64 `json:"loom_id" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		// Insert into mapping table, ensure uniqueness
		_, err := db.Exec("INSERT INTO worker_looms (worker_id, loom_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", req.WorkerID, req.LoomID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "loom assigned to worker successfully"})
	}
}

// UnassignLoom removes a worker-loom mapping
func UnassignLoom(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		workerID, err1 := strconv.Atoi(c.Query("worker_id"))
		loomID, err2 := strconv.Atoi(c.Query("loom_id"))

		if err1 != nil || err2 != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid IDs"})
			return
		}

		_, err := db.Exec("DELETE FROM worker_looms WHERE worker_id=$1 AND loom_id=$2", workerID, loomID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to unassign loom"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "loom unassigned successfully"})
	}
}
func GetLoomMonths(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {

		query := `
		SELECT
			lm.id,
			lm.loom_id,
			TO_CHAR(lm.month_start, 'YYYY-MM') AS month,
			lm.month_start,
			lm.month_end,
			COALESCE(SUM(wp.saree_count), 0) AS total_sarees
		FROM loom_month lm
		LEFT JOIN worker_production wp
			ON wp.loom_month_id = lm.id
		GROUP BY lm.id, lm.loom_id, lm.month_start, lm.month_end
		ORDER BY lm.loom_id, lm.month_start
		`

		rows, err := db.Query(query)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var result []models.LoomMonthSummary

		for rows.Next() {
			var lm models.LoomMonthSummary
			var endDate sql.NullTime

			if err := rows.Scan(
				&lm.ID,
				&lm.LoomNo,
				&lm.Month,
				&lm.StartDate,
				&endDate,
				&lm.TotalSarees,
			); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			// Handle NULL end_date
			if endDate.Valid {
				lm.EndDate = &endDate.Time
			} else {
				lm.EndDate = nil // ongoing month
			}

			result = append(result, lm)
		}

		c.JSON(http.StatusOK, result)
	}
}
