package transport

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email" example:"popka@gvega.com"`
	Password string `json:"password" binding:"required" example:"fras231a"`
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}
