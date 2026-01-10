package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func MarkProduction(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Date  string `json:"date"` 
			Count int    `json:"count"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		var workerID *int64
		err := db.QueryRow("SELECT worker_id FROM users WHERE id = $1", userID).Scan(&workerID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user profile"})
			return
		}

		if workerID == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user is not linked to a worker profile"})
			return
		}

		// Use today's date if not provided
		date := req.Date
		if date == "" {
			date = time.Now().Format("2006-01-02")
		}

		_, err = db.Exec("INSERT INTO production (worker_id, date, count) VALUES ($1, $2, $3)", *workerID, date, req.Count)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to log production"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "production logged successfully"})
	}
}
