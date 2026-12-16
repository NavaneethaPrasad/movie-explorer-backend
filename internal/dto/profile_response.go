package dto

type ProfileResponse struct {
	ID           string `json:"id"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Username     string `json:"username"`
	Email         string `json:"email"`
	Role         string `json:"role"`
	ProfileImage string `json:"profile_image"`
	IsVerified   bool   `json:"is_verified"`
}