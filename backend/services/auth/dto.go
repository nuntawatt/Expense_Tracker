package auth

import "expense-tracker/models"

type SignupRequest struct {
	Username        string `json:"username" validate:"required,min=3,max=20,alphanum"`
	Email           string `json:"email" validate:"required,email,max=255"`
	Password        string `json:"password" validate:"required,min=8,max=72,password"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password"`
}

type SignupUserResponse struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Email      string      `json:"email"`
	ProfileURL *string     `json:"profile_url"`
	Role       models.Role `json:"role"`
}

type SignupResponse struct {
	User  SignupUserResponse `json:"user"`
	Token string             `json:"token"`
}

type SigninRequest struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required"`
}

type SigninResponse struct {
	User  SignupUserResponse `json:"user"`
	Token string             `json:"token"`
}
