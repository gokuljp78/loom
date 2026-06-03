package requests

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	repo *Repository
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{repo: NewRepository(db)}
}

func (h *Handler) ListLoomAvailability(c *gin.Context) {
	list, err := h.repo.ListLoomAvailability()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if list == nil {
		list = []LoomAvailability{}
	}
	c.JSON(http.StatusOK, gin.H{"looms": list})
}

func (h *Handler) Submit(c *gin.Context) {
	var req struct {
		LoomNo         int    `json:"loom_no" binding:"required"`
		SareeCount     int    `json:"saree_count" binding:"required"`
		ProductionDate string `json:"production_date"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if req.SareeCount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "saree count must be positive"})
		return
	}

	userID, _ := c.Get("user_id")
	workerID, err := h.repo.WorkerIDFromUser(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.repo.RequireAdmitted(workerID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	prodDate := h.repo.ParseProdDate(req.ProductionDate)
	id, err := h.repo.CreatePending(workerID, req.LoomNo, req.SareeCount, prodDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "submitted for manager approval",
		"request_id": id,
		"status":     "pending",
	})
}

func (h *Handler) MyRequests(c *gin.Context) {
	userID, _ := c.Get("user_id")
	workerID, err := h.repo.WorkerIDFromUser(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	list, err := h.repo.ListByWorker(workerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"requests": list})
}

func (h *Handler) MyStatus(c *gin.Context) {
	userID, _ := c.Get("user_id")
	workerID, err := h.repo.WorkerIDFromUser(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	status, err := h.repo.WorkerAdmissionStatus(workerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"admission_status": status,
		"can_submit":       status == "admitted",
	})
}

func (h *Handler) ListPending(c *gin.Context) {
	list, err := h.repo.ListPending()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"requests": list})
}

func (h *Handler) Approve(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request id"})
		return
	}
	pr, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "request not found"})
		return
	}
	if pr.Status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request already processed"})
		return
	}
	if err := h.repo.ApproveAndRecord(pr); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "approved and added to production count"})
}

func (h *Handler) Reject(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request id"})
		return
	}
	var body struct {
		Remarks string `json:"remarks" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "remarks are required for rejection"})
		return
	}
	pr, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "request not found"})
		return
	}
	if pr.Status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request already processed"})
		return
	}
	if err := h.repo.Reject(id, body.Remarks); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "rejected", "status": "rejected"})
}
