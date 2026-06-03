package attendance

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	db *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) Mark(c *gin.Context) {
	var req struct {
		WorkerID int64 `json:"worker_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	today := time.Now().Format("2006-01-02")
	_, err := h.db.Exec(
		"INSERT INTO attendance (worker_id, date, present) VALUES (?, ?, 1) ON DUPLICATE KEY UPDATE present = 1",
		req.WorkerID, today,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to mark attendance"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "attendance marked"})
}
