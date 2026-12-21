package dto

type UpdateMovieRequest struct {
	Title         string `json:"title" binding:"required"`
	OriginalTitle string `json:"original_title"`
	Overview      string `json:"overview"`
	ReleaseDate   string `json:"release_date"`
	Runtime       int    `json:"runtime"`
	PosterURL     string `json:"poster_url"`
	BackdropURL   string `json:"backdrop_url"`
}