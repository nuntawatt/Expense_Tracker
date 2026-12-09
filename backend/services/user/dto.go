package user

type UpdateProfileRequest struct {
	Name       string `json:"name" validate:"required,min=3,max=100"`
	ProfileURL string `json:"profile_url"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=72,password"`
}

type ProfileResponse struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Email      string  `json:"email"`
	ProfileURL *string `json:"profile_url"`
}
