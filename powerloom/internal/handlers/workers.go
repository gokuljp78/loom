package handlers

import (
	"database/sql"
	"net/http"
	"fmt"

	"github.com/gin-gonic/gin"
)

// Worker struct
type Worker struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// CreateWorker adds a new worker
func CreateWorker(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Name string `json:"name" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		_, err := db.Exec("INSERT INTO workers (name) VALUES ($1)", req.Name)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "worker created successfully"})
	}
}

// ListWorkers returns all workers
func ListWorkers(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query("SELECT id, name FROM workers")
		if err != nil {
			fmt.Println("Error querying workers:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch workers"})
			return
		}
		defer rows.Close()

		var workers []Worker
		for rows.Next() {
			var w Worker
			if err := rows.Scan(&w.ID, &w.Name); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read worker data"})
				return
			}
			workers = append(workers, w)
		}

		c.JSON(http.StatusOK, gin.H{"workers": workers})
	}
}
