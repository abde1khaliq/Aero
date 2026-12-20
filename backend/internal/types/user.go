package types

type User struct {
	ID       int32
	Username string
	Email    string
	Password string
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AuthUser struct {
	User
	Token string
}
