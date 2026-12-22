package dto

type GenreResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PersonResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type MovieDetailsResponse struct {
	ID            string           `json:"id"`
	Title         string           `json:"title"`
	OriginalTitle string           `json:"original_title"`
	Overview      string           `json:"overview"`
	ReleaseDate   string           `json:"release_date"`
	Runtime       int              `json:"runtime"`
	PosterURL     string           `json:"poster_url"`
	BackdropURL   string           `json:"backdrop_url"`

	Genres []GenreResponse  `json:"genres"`
	People []PersonResponse `json:"people"`
}