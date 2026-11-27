package model

type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
}

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
