package looms

import (
	"database/sql"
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

func (h *Handler) Add(c *gin.Context) {
	var req struct {
		LoomNo int `json:"loom_no" binding:"required,min=1,max=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid loom number (1-6)"})
		return
	}
	if err := h.repo.AddLoom(req.LoomNo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "loom added successfully"})
}

func (h *Handler) List(c *gin.Context) {
	looms, err := h.repo.ListLooms()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch looms"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"looms": looms})
}

func (h *Handler) Edit(c *gin.Context) {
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
	if err := h.repo.EditLoom(loomID, req.LoomNo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update loom"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "loom updated successfully"})
}

func (h *Handler) Assign(c *gin.Context) {
	var req struct {
		WorkerID int64 `json:"worker_id" binding:"required"`
		LoomID   int64 `json:"loom_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if err := h.repo.Assign(req.WorkerID, req.LoomID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "loom assigned to worker successfully"})
}

func (h *Handler) Unassign(c *gin.Context) {
	workerID, err1 := strconv.Atoi(c.Query("worker_id"))
	loomID, err2 := strconv.Atoi(c.Query("loom_id"))
	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid IDs"})
		return
	}
	if err := h.repo.Unassign(workerID, loomID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to unassign loom"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "loom unassigned successfully"})
}

func (h *Handler) StartMonth(c *gin.Context) {
	var req struct {
		LoomNo     int    `json:"loom_no"`
		MonthStart string `json:"month_start"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	parsed, err := time.Parse("2006-01-02", req.MonthStart)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}
	id, err := h.repo.StartMonth(req.LoomNo, parsed)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id})
}

func (h *Handler) AddPriceSlab(c *gin.Context) {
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
	if err := h.repo.AddPriceSlab(req.LoomMonthID, req.From, req.To, req.Price); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "price slab added"})
}

func (h *Handler) GetPriceSlabs(c *gin.Context) {
	monthID, err := strconv.Atoi(c.Param("loom_month_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid loom_month_id"})
		return
	}
	slabs, err := h.repo.GetPriceSlabs(monthID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, slabs)
}

func (h *Handler) GetCurrentMonth(c *gin.Context) {
	loomNo, err := strconv.Atoi(c.Param("loom_no"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid loom_no"})
		return
	}
	data, err := h.repo.GetCurrentMonth(loomNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func (h *Handler) ListMonths(c *gin.Context) {
	months, err := h.repo.ListMonths()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, months)
}

func (h *Handler) AllMonthsDetails(c *gin.Context) {
	details, err := h.repo.AllMonthsDetails()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, details)
}
