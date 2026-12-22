package dto

type CreatePersonRequest struct {
	Name         string `json:"name" binding:"required"`
	Biography    string `json:"biography"`
	DateOfBirth  string `json:"date_of_birth"`
	ProfileImage string `json:"profile_image"`
}

type UpdatePersonRequest struct {
	Name         string `json:"name" binding:"required"`
	Biography    string `json:"biography"`
	DateOfBirth  string `json:"date_of_birth"`
	ProfileImage string `json:"profile_image"`
}