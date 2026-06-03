package payroll

import (
	"database/sql"
	"fmt"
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

func (h *Handler) ManagerWorkersPerformance(c *gin.Context) {
	type WorkerPerf struct {
		ID                 int64   `json:"id"`
		Name               string  `json:"name"`
		TotalSarees        int     `json:"total_sarees"`
		LoomMonths         int     `json:"loom_months"`
		LoomsWorked        int     `json:"looms_worked"`
		TotalEarnings      int     `json:"total_earnings"`
		LastProductionDate *string `json:"last_production_date"`
	}

	rows, err := h.db.Query(`
		SELECT w.id, w.name,
			COALESCE(SUM(wp.saree_count), 0) AS total_sarees,
			COUNT(DISTINCT wp.loom_month_id) AS loom_months,
			COUNT(DISTINCT wp.loom_id) AS looms_worked,
			MAX(wp.production_date) AS last_production
		FROM workers w
		LEFT JOIN worker_production wp ON wp.worker_id = w.id
		GROUP BY w.id, w.name
		ORDER BY total_sarees DESC, w.name`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var workers []WorkerPerf
	var summarySarees, summaryEarnings int

	for rows.Next() {
		var w WorkerPerf
		var lastDate sql.NullTime
		if err := rows.Scan(&w.ID, &w.Name, &w.TotalSarees, &w.LoomMonths, &w.LoomsWorked, &lastDate); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if lastDate.Valid {
			s := lastDate.Time.Format("2006-01-02")
			w.LastProductionDate = &s
		}
		w.TotalEarnings, _ = CalcWorkerTotalEarnings(h.db, w.ID)
		summarySarees += w.TotalSarees
		summaryEarnings += w.TotalEarnings
		workers = append(workers, w)
	}

	c.JSON(http.StatusOK, gin.H{
		"summary": gin.H{
			"total_workers":  len(workers),
			"total_sarees":   summarySarees,
			"total_earnings": summaryEarnings,
		},
		"workers": workers,
	})
}

func (h *Handler) CalculatePayment(c *gin.Context) {
	workerID := c.Param("worker_id")
	loomMonthID := c.Query("loom_month_id")

	type LoomPayment struct {
		LoomNo        int `json:"loom_no"`
		TotalSaree    int `json:"total_saree"`
		PricePerSaree int `json:"price_per_saree"`
		Payment       int `json:"payment"`
	}

	rows, err := h.db.Query(`
		SELECT l.loom_no, COALESCE(SUM(wp.saree_count), 0)
		FROM worker_production wp
		JOIN looms l ON l.id = wp.loom_id
		WHERE wp.worker_id = ? AND wp.loom_month_id = ?
		GROUP BY l.loom_no
		ORDER BY l.loom_no`, workerID, loomMonthID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var result []LoomPayment
	grandTotal := 0
	for rows.Next() {
		var lp LoomPayment
		if err := rows.Scan(&lp.LoomNo, &lp.TotalSaree); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		err = h.db.QueryRow(`
			SELECT price FROM loom_price_slab
			WHERE loom_month_id = ? AND ? BETWEEN saree_from AND saree_to
			ORDER BY saree_from DESC LIMIT 1`,
			loomMonthID, lp.TotalSaree,
		).Scan(&lp.PricePerSaree)
		if err != nil {
			lp.PricePerSaree = 0
			lp.Payment = 0
		} else {
			lp.Payment = lp.TotalSaree * lp.PricePerSaree
		}
		grandTotal += lp.Payment
		result = append(result, lp)
	}

	c.JSON(http.StatusOK, gin.H{
		"worker_id": workerID, "loom_month": loomMonthID,
		"loom_wise": result, "total_payment": grandTotal,
	})
}

func (h *Handler) GetLoomAndPrice(c *gin.Context) {
	workerID := c.Param("worker_id")
	type Result struct {
		LoomNo      int `json:"loom_no"`
		LoomMonthID int `json:"loom_month_id"`
		TotalSaree  int `json:"total_saree"`
		Price       int `json:"price_per_saree"`
	}
	rows, err := h.db.Query(`
		SELECT l.loom_no, wp.loom_month_id, SUM(wp.saree_count)
		FROM worker_production wp
		JOIN loom_month lm ON lm.id = wp.loom_month_id
		JOIN looms l ON l.id = lm.loom_id
		WHERE wp.worker_id = ?
		GROUP BY l.loom_no, wp.loom_month_id
		ORDER BY l.loom_no`, workerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	var result []Result
	for rows.Next() {
		var r Result
		if err := rows.Scan(&r.LoomNo, &r.LoomMonthID, &r.TotalSaree); err != nil {
			continue
		}
		_ = h.db.QueryRow(`
			SELECT price FROM loom_price_slab
			WHERE loom_month_id = ? AND ? BETWEEN saree_from AND saree_to
			LIMIT 1`, r.LoomMonthID, r.TotalSaree,
		).Scan(&r.Price)
		result = append(result, r)
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) GetPriceSplit(c *gin.Context) {
	workerID := c.Param("worker_id")
	type Slab struct {
		Range  string `json:"range"`
		Count  int    `json:"count"`
		Price  int    `json:"price"`
		Amount int    `json:"amount"`
	}
	type LoomResult struct {
		LoomNo      int        `json:"loom_no"`
		LoomMonthID int        `json:"loom_month_id"`
		MonthStart  time.Time  `json:"month_start"`
		MonthEnd    *time.Time `json:"month_end"`
		TotalSaree  int        `json:"total_saree"`
		Slabs       []Slab     `json:"slab_breakup"`
		TotalAmount int        `json:"total_amount"`
	}

	rows, err := h.db.Query(`
		SELECT lm.id, l.loom_no, lm.month_start, lm.month_end, SUM(wp.saree_count)
		FROM worker_production wp
		JOIN loom_month lm ON lm.id = wp.loom_month_id
		JOIN looms l ON l.id = lm.loom_id
		WHERE wp.worker_id = ?
		GROUP BY lm.id, l.loom_no, lm.month_start, lm.month_end
		ORDER BY l.loom_no`, workerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var response []LoomResult
	for rows.Next() {
		var r LoomResult
		var end sql.NullTime
		if err := rows.Scan(&r.LoomMonthID, &r.LoomNo, &r.MonthStart, &end, &r.TotalSaree); err != nil {
			continue
		}
		if end.Valid {
			r.MonthEnd = &end.Time
		}
		slabRows, err := h.db.Query(`
			SELECT saree_from, saree_to, price FROM loom_price_slab
			WHERE loom_month_id = ? ORDER BY saree_from`, r.LoomMonthID)
		if err != nil {
			continue
		}
		remaining := r.TotalSaree
		for slabRows.Next() && remaining > 0 {
			var from, to, price int
			if err := slabRows.Scan(&from, &to, &price); err != nil {
				break
			}
			slabSize := to - from + 1
			count := slabSize
			if remaining < slabSize {
				count = remaining
			}
			amount := count * price
			remaining -= count
			r.TotalAmount += amount
			r.Slabs = append(r.Slabs, Slab{
				Range: fmt.Sprintf("%d-%d", from, to), Count: count, Price: price, Amount: amount,
			})
		}
		slabRows.Close()
		response = append(response, r)
	}
	c.JSON(http.StatusOK, response)
}
