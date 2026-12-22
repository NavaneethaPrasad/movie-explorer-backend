package dto

type AssignGenresRequest struct {
	GenreIDs []string `json:"genre_ids" binding:"required"`
}