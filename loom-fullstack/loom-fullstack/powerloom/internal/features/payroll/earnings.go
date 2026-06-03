package payroll

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type EarningsEntry struct {
	ProductionID   int64      `json:"production_id"`
	RequestID      *int64     `json:"request_id,omitempty"`
	LoomNo         int        `json:"loom_no"`
	SareeCount     int        `json:"saree_count"`
	ProductionDate string     `json:"production_date"`
	ApprovedAt     string     `json:"approved_at"`
	Amount         int        `json:"amount"`
	SlabBreakup    []SlabLine `json:"slab_breakup"`
}

func (h *Handler) workerIDFromUser(c *gin.Context) (int64, error) {
	userID, _ := c.Get("user_id")
	var role string
	var workerID sql.NullInt64
	err := h.db.QueryRow(
		"SELECT role, worker_id FROM users WHERE id = ?", userID,
	).Scan(&role, &workerID)
	if err != nil {
		return 0, fmt.Errorf("user not found")
	}
	if role != "worker" || !workerID.Valid {
		return 0, fmt.Errorf("worker profile not linked")
	}
	return workerID.Int64, nil
}

func (h *Handler) GetMyEarnings(c *gin.Context) {
	workerID, err := h.workerIDFromUser(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rows, err := h.db.Query(`
		SELECT wp.id, wp.loom_month_id, wp.saree_count, wp.production_date, wp.created_at,
			l.loom_no,
			(SELECT pr.id FROM production_requests pr
			 WHERE pr.worker_id = wp.worker_id AND pr.loom_id = wp.loom_id
			   AND pr.saree_count = wp.saree_count AND pr.production_date = wp.production_date
			   AND pr.status = 'approved'
			 ORDER BY pr.reviewed_at DESC LIMIT 1) AS request_id
		FROM worker_production wp
		JOIN looms l ON l.id = wp.loom_id
		WHERE wp.worker_id = ?
		ORDER BY wp.created_at ASC`, workerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type prodRow struct {
		id, monthID        int64
		loomNo             int
		count              int
		date               string
		created            time.Time
		requestID          sql.NullInt64
	}
	var all []prodRow
	cumulative := make(map[int64]int)

	for rows.Next() {
		var p prodRow
		var count int64
		var loomNo int64
		var prodDate time.Time
		if err := rows.Scan(&p.id, &p.monthID, &count, &prodDate, &p.created, &loomNo, &p.requestID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		p.count = int(count)
		p.loomNo = int(loomNo)
		p.date = prodDate.Format("2006-01-02")
		all = append(all, p)
	}

	byID := make(map[int64]EarningsEntry)
	for _, p := range all {
		before := cumulative[p.monthID]
		amount, slabs := CalcMarginalEarnings(h.db, int(p.monthID), before, p.count)
		cumulative[p.monthID] = before + p.count

		entry := EarningsEntry{
			ProductionID:   p.id,
			LoomNo:         p.loomNo,
			SareeCount:     p.count,
			ProductionDate: p.date,
			ApprovedAt:     p.created.Format("2006-01-02 15:04"),
			Amount:         amount,
			SlabBreakup:    slabs,
		}
		if p.requestID.Valid {
			rid := p.requestID.Int64
			entry.RequestID = &rid
		}
		byID[p.id] = entry
	}

	entries := make([]EarningsEntry, 0, len(all))
	for i := len(all) - 1; i >= 0; i-- {
		entries = append(entries, byID[all[i].id])
	}

	totalSarees := 0
	totalEarnings := 0
	for _, e := range entries {
		totalSarees += e.SareeCount
		totalEarnings += e.Amount
	}

	if entries == nil {
		entries = []EarningsEntry{}
	}

	c.JSON(http.StatusOK, gin.H{
		"summary": gin.H{
			"total_sarees":   totalSarees,
			"total_earnings": totalEarnings,
			"entry_count":    len(entries),
		},
		"entries": entries,
	})
}
