package production

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"powerloom/internal/features/looms"
)

type Handler struct {
	db       *sql.DB
	loomRepo *looms.Repository
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db, loomRepo: looms.NewRepository(db)}
}

func (h *Handler) Mark(c *gin.Context) {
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
	var workerID sql.NullInt64
	err := h.db.QueryRow("SELECT worker_id FROM users WHERE id = ?", userID).Scan(&workerID)
	if err != nil || !workerID.Valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user is not linked to a worker profile"})
		return
	}
	date := req.Date
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	_, err = h.db.Exec(
		"INSERT INTO production (worker_id, date, count) VALUES (?, ?, ?)",
		workerID.Int64, date, req.Count,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to log production"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "production logged successfully"})
}

func (h *Handler) Add(c *gin.Context) {
	var req struct {
		WorkerID       int    `json:"worker_id"`
		LoomNo         int    `json:"loom_no"`
		SareeCount     int    `json:"saree_count"`
		ProductionDate string `json:"production_date"`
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

	monthID, loomID, err := h.loomRepo.OpenMonthIDByLoomNo(req.LoomNo)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no open production month found for this loom"})
		return
	}

	var loomTotal int
	err = h.db.QueryRow(`
		SELECT COALESCE(SUM(saree_count), 0) FROM worker_production
		WHERE loom_month_id = ? AND loom_id = ?`,
		monthID, loomID,
	).Scan(&loomTotal)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var allowed int
	err = h.db.QueryRow(`
		SELECT COALESCE(NULLIF(warp_total, 0), (
			SELECT COALESCE(MAX(saree_to), 0) FROM loom_price_slab WHERE loom_month_id = ?
		)) FROM loom_month WHERE id = ?`, monthID, monthID,
	).Scan(&allowed)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if loomTotal+req.SareeCount > allowed {
		remaining := allowed - loomTotal
		c.JSON(http.StatusOK, gin.H{
			"warning": fmt.Sprintf(
				"Cannot add %d sarees. Only %d sarees remaining for this month",
				req.SareeCount, remaining,
			),
			"remaining": remaining,
		})
		return
	}

	_, err = h.db.Exec(`
		INSERT INTO worker_production (worker_id, loom_month_id, saree_count, production_date, loom_id)
		VALUES (?, ?, ?, STR_TO_DATE(?, '%Y-%m-%d'), ?)`,
		req.WorkerID, monthID, req.SareeCount, prodDate.Format("2006-01-02"), loomID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "production recorded"})
}
