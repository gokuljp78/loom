package auth

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func Register(r *gin.RouterGroup, db *sql.DB, jwtKey string) {
	h := NewHandler(db, jwtKey)
	r.POST("/login", h.Login)
	r.POST("/register", h.Register)
}
