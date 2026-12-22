package repositories

import (
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/config"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
	"github.com/google/uuid"
)

type MovieGenreRepository struct{}

func NewMovieGenreRepository() *MovieGenreRepository {
	return &MovieGenreRepository{}
}

func (r *MovieGenreRepository) ReplaceGenres(movieID string, genreIDs []string) error {

	config.DB.Where("movie_id = ?", movieID).Delete(&models.MovieGenre{})

	for _, genreID := range genreIDs {

		record := models.MovieGenre{
			MovieID: uuid.MustParse(movieID),
			GenreID: uuid.MustParse(genreID),
		}

		if err := config.DB.Create(&record).Error; err != nil {
			return err
		}
	}

	return nil
}

func (r *MovieGenreRepository) GetGenresByMovieID(movieID string) ([]models.Genre, error) {

	var genres []models.Genre

	err := config.DB.
		Table("genres").
		Select("genres.*").
		Joins("JOIN movie_genres ON movie_genres.genre_id = genres.id").
		Where("movie_genres.movie_id = ?", movieID).
		Find(&genres).Error

	if err != nil {
		return nil, err
	}

	return genres, nil
}