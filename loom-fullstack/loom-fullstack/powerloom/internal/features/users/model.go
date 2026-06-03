package users

type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	WorkerID *int64 `json:"worker_id"`
}
