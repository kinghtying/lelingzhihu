package models

type LoginRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type Admin struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
