package dto

type AssignPersonRequest struct {
	PersonID string `json:"person_id" binding:"required"`
	RoleID   string `json:"role_id" binding:"required"`
}