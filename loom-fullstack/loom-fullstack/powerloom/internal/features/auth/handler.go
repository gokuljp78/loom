package auth

import (
	"database/sql"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	platformauth "powerloom/internal/auth"
	"powerloom/internal/features/users"
)

type Handler struct {
	repo     *Repository
	userRepo *users.Repository
	jwtKey   string
}

func NewHandler(db *sql.DB, jwtKey string) *Handler {
	return &Handler{
		repo:     NewRepository(db),
		userRepo: users.NewRepository(db),
		jwtKey:   jwtKey,
	}
}

func (h *Handler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	id, hash, role, workerID, err := h.repo.FindByUsername(req.Username)
	if err != nil || !platformauth.Verify(hash, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if role == "worker" && !workerID.Valid {
		if wid, linkErr := h.userRepo.EnsureWorkerLinked(id, req.Username); linkErr == nil {
			workerID = sql.NullInt64{Int64: wid, Valid: true}
		}
	}

	admissionStatus := ""
	if role == "worker" && workerID.Valid {
		admissionStatus, _ = h.userRepo.WorkerAdmissionStatus(workerID.Int64)
	}

	token, _ := platformauth.Generate(id, role, h.jwtKey)
	user := gin.H{"id": id, "username": req.Username, "worker_id": nil}
	if workerID.Valid {
		user["worker_id"] = workerID.Int64
	}
	if admissionStatus != "" {
		user["admission_status"] = admissionStatus
	}

	c.JSON(http.StatusOK, gin.H{"token": token, "role": role, "user": user})
}

func (h *Handler) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required,min=6"`
		Role     string `json:"role"`
		Name     string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	role := strings.ToLower(strings.TrimSpace(req.Role))
	if role == "" {
		role = "worker"
	}
	if role != "worker" && role != "manager" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "role must be worker or manager"})
		return
	}

	if role == "worker" && strings.TrimSpace(req.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "worker name is required"})
		return
	}

	if _, _, _, _, err := h.repo.FindByUsername(req.Username); err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	if role == "worker" {
		if err := h.userRepo.CreateWorkerUser(req.Username, string(hash), strings.TrimSpace(req.Name)); err != nil {
			if strings.Contains(err.Error(), "Duplicate") {
				c.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else if err := h.userRepo.Create(req.Username, string(hash), role, nil); err != nil {
		if strings.Contains(err.Error(), "Duplicate") {
			c.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	msg := "registration successful"
	if role == "worker" {
		msg = "registration successful — wait for manager approval before you can submit weave counts"
	}
	c.JSON(http.StatusCreated, gin.H{"message": msg})
}
