package dtos

type UserSignUpDTO struct {
	UserName  string     `json:"user_name" binding:"required"`
	Password  string     `json:"password" binding:"required"`
	Email     string     `json:"email" binding:"required,email"`
	FirstName string     `json:"first_name" binding:"required"`
	LastName  string     `json:"last_name" binding:"required"`
	Phone     string     `json:"phone" binding:"required"`
}

type UserLoginDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}