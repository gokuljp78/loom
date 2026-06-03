package manager

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	repo *Repository
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{repo: NewRepository(db)}
}

func (h *Handler) Dashboard(c *gin.Context) {
	data, err := h.repo.GetDashboard()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *Handler) AddWarp(c *gin.Context) {
	var req struct {
		LoomNo     int    `json:"loom_no" binding:"required"`
		WarpTotal  int    `json:"warp_total" binding:"required"`
		MonthStart string `json:"month_start"`
		Price      int    `json:"price"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	start := time.Now()
	if req.MonthStart != "" {
		var err error
		start, err = time.Parse("2006-01-02", req.MonthStart)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "use date format YYYY-MM-DD"})
			return
		}
	}
	result, err := h.repo.AddWarp(req.LoomNo, start, req.WarpTotal, req.Price)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": fmt.Sprintf("Warp started on loom %d with capacity %d", req.LoomNo, req.WarpTotal),
		"result":  result,
	})
}

func (h *Handler) ScheduleUpcoming(c *gin.Context) {
	var req struct {
		LoomNo     int    `json:"loom_no" binding:"required"`
		WarpTotal  int    `json:"warp_total" binding:"required"`
		MonthStart string `json:"month_start"`
		Price      int    `json:"price"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	start := time.Now()
	if req.MonthStart != "" {
		var err error
		start, err = time.Parse("2006-01-02", req.MonthStart)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "use date format YYYY-MM-DD"})
			return
		}
	}
	if err := h.repo.ScheduleUpcoming(req.LoomNo, start, req.WarpTotal, req.Price); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf(
			"Upcoming warp saved for loom %d (%d sarees). It will activate when the current warp is fully woven.",
			req.LoomNo, req.WarpTotal,
		),
	})
}

func (h *Handler) ActivateUpcoming(c *gin.Context) {
	var req struct {
		LoomNo int `json:"loom_no" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	result, err := h.repo.ActivateUpcoming(req.LoomNo)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf(
			"Upcoming warp activated on loom %d — previous %d/%d complete, new capacity %d",
			req.LoomNo, result.PreviousWoven, result.PreviousCapacity, result.NewCapacity,
		),
		"result": result,
	})
}

func (h *Handler) UpdateWarpCapacity(c *gin.Context) {
	loomNo, err := strconv.Atoi(c.Param("loom_no"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid loom number"})
		return
	}
	var req struct {
		WarpTotal int `json:"warp_total" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if err := h.repo.UpdateWarpCapacity(loomNo, req.WarpTotal); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "warp capacity updated"})
}

func (h *Handler) ListPendingWorkerRegistrations(c *gin.Context) {
	list, err := h.repo.ListPendingWorkerRegistrations()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if list == nil {
		list = []PendingWorkerRegistration{}
	}
	c.JSON(http.StatusOK, gin.H{"workers": list})
}

func (h *Handler) AdmitWorker(c *gin.Context) {
	workerID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid worker id"})
		return
	}
	if err := h.repo.AdmitWorker(workerID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "worker admitted — they can now submit weave counts"})
}

func (h *Handler) ListWorkersPerformance(c *gin.Context) {
	list, err := h.repo.ListWorkersForPerformance()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if list == nil {
		list = []WorkerListItem{}
	}
	c.JSON(http.StatusOK, gin.H{"workers": list})
}

func (h *Handler) WorkerPerformanceChart(c *gin.Context) {
	workerID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid worker id"})
		return
	}
	chart, err := h.repo.GetWorkerPerformanceChart(workerID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, chart)
}

func (h *Handler) RejectWorkerRegistration(c *gin.Context) {
	workerID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid worker id"})
		return
	}
	if err := h.repo.RejectWorkerRegistration(workerID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "registration rejected"})
}

