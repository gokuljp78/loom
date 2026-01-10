package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"powerloom/internal/auth"
)

// Login handles user authentication
func Login(db *sql.DB, key string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		var id int64
		var hash string
		var role string
		var workerID sql.NullInt64 // worker_id can be NULL

		err := db.QueryRow(
			"SELECT id, password, role, worker_id FROM users WHERE username=$1",
			req.Username,
		).Scan(&id, &hash, &role, &workerID)

		if err != nil || !auth.Verify(hash, req.Password) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}

		token, _ := auth.Generate(id, role, key)

		// Build the response
		resp := gin.H{
			"token":    token,
			"role":     role,
			"user": gin.H{
				"id":       id,
				"username": req.Username,
				"worker_id": nil,
			},
		}

		if workerID.Valid {
			resp["user"].(gin.H)["worker_id"] = workerID.Int64
		}

		c.JSON(http.StatusOK, resp)
	}
}


// ListUsers returns all users
func ListUsers(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query("SELECT id, username, role, worker_id FROM users")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query users"})
			return
		}
		defer rows.Close()

		type User struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
			Role     string `json:"role"`
			WorkerID *int64 `json:"worker_id"`
		}

		var users []User
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Username, &u.Role, &u.WorkerID); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read user data"})
				return
			}
			users = append(users, u)
		}

		c.JSON(http.StatusOK, gin.H{"users": users})
	}
}

// CreateUser inserts a new user
func CreateUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Username string `json:"username" binding:"required"`
			Password string `json:"password" binding:"required"`
			Role     string `json:"role" binding:"required"`
			WorkerID *int64 `json:"worker_id"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
			return
		}

		_, err = db.Exec(
			"INSERT INTO users (username, password, role, worker_id) VALUES ($1, $2, $3, $4)",
			req.Username, string(hash), req.Role, req.WorkerID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "user created successfully"})
	}
}

// UpdateUser modifies an existing user
func UpdateUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		userID, err := strconv.Atoi(idParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
			return
		}

		var req struct {
			Username *string `json:"username"`
			Password *string `json:"password"`
			Role     *string `json:"role"`
			WorkerID *int64  `json:"worker_id"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		// Build dynamic query
		query := "UPDATE users SET "
		args := []interface{}{}
		argPos := 1

		if req.Username != nil {
			query += "username=$" + strconv.Itoa(argPos) + ", "
			args = append(args, *req.Username)
			argPos++
		}
		if req.Password != nil {
			hash, _ := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
			query += "password=$" + strconv.Itoa(argPos) + ", "
			args = append(args, string(hash))
			argPos++
		}
		if req.Role != nil {
			query += "role=$" + strconv.Itoa(argPos) + ", "
			args = append(args, *req.Role)
			argPos++
		}
		if req.WorkerID != nil {
			query += "worker_id=$" + strconv.Itoa(argPos) + ", "
			args = append(args, *req.WorkerID)
			argPos++
		}

		if len(args) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no fields to update"})
			return
		}

		query = query[:len(query)-2] // remove last comma
		query += " WHERE id=$" + strconv.Itoa(argPos)
		args = append(args, userID)

		_, err = db.Exec(query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "user updated successfully"})
	}
}

// DeleteUser removes a user
func DeleteUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		userID, err := strconv.Atoi(idParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
			return
		}

		_, err = db.Exec("DELETE FROM users WHERE id=$1", userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete user"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "user deleted successfully"})
	}
}











// package handlers

// import (
// 	"database/sql"
// 	"net/http"

// 	"github.com/gin-gonic/gin"
// 	"powerloom/internal/auth"
// 	"golang.org/x/crypto/bcrypt"
// )

// func Login(db *sql.DB, key string) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		var req struct {
// 			Username string `json:"username"`
// 			Password string `json:"password"`
// 		}

// 		if err := c.ShouldBindJSON(&req); err != nil {
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
// 			return
// 		}

// 		var id int64
// 		var hash string
// 		var role string

// 		err := db.QueryRow(
// 			"SELECT id, password, role FROM users WHERE username = $1",
// 			req.Username,
// 		).Scan(&id, &hash, &role)

// 		if err != nil || !auth.Verify(hash, req.Password) {
// 			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
// 			return
// 		}

// 		token, _ := auth.Generate(id, role, key)
// 		c.JSON(http.StatusOK, gin.H{
// 			"token": token,
// 			"role":  role,
// 		})
// 	}
// }
// func ListUsers(db *sql.DB) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		rows, err := db.Query("SELECT id, username, role, worker_id FROM users")
// 		if err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query users"})
// 			return
// 		}
// 		defer rows.Close()

// 		type User struct {
// 			ID       int64  `json:"id"`
// 			Username string `json:"username"`
// 			Role     string `json:"role"`
// 			WorkerID *int64 `json:"worker_id"` // nullable
// 		}

// 		var users []User
// 		for rows.Next() {
// 			var u User
// 			err := rows.Scan(&u.ID, &u.Username, &u.Role, &u.WorkerID)
// 			if err != nil {
// 				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read user data"})
// 				return
// 			}
// 			users = append(users, u)
// 		}

// 		c.JSON(http.StatusOK, gin.H{"users": users})
// 	}
// }
// func CreateUser(db *sql.DB) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		var req struct {
// 			Username string `json:"username" binding:"required"`
// 			Password string `json:"password" binding:"required"`
// 			Role     string `json:"role" binding:"required"`
// 			WorkerID *int64 `json:"worker_id"` // optional
// 		}

// 		if err := c.ShouldBindJSON(&req); err != nil {
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
// 			return
// 		}

// 		// Hash the password
// 		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
// 		if err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
// 			return
// 		}

// 		// Insert user into database
// 		_, err = db.Exec(
// 			"INSERT INTO users (username, password, role, worker_id) VALUES ($1, $2, $3, $4)",
// 			req.Username, string(hash), req.Role, req.WorkerID,
// 		)
// 		if err != nil {
//     c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
//     return
// }
// 		// if err != nil {
// 		// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
// 		// 	return
// 		// }

// 		c.JSON(http.StatusCreated, gin.H{"message": "user created successfully"})
// 	}
// }