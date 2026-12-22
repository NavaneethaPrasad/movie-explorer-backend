package repositories

import (
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/config"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
)

type GenreRepository struct{}

func NewGenreRepository() *GenreRepository {
	return &GenreRepository{}
}

func (r *GenreRepository) Create(genre *models.Genre) error {
	return config.DB.Create(genre).Error
}

func (r *GenreRepository) GetAll() ([]models.Genre, error) {
	var genres []models.Genre

	err := config.DB.Find(&genres).Error
	if err != nil {
		return nil, err
	}

	return genres, nil
}

func (r *GenreRepository) GetByID(id string) (*models.Genre, error) {
	var genre models.Genre

	err := config.DB.Where("id = ?", id).First(&genre).Error
	if err != nil {
		return nil, err
	}

	return &genre, nil
}

func (r *GenreRepository) Update(genre *models.Genre) error {
	return config.DB.Save(genre).Error
}

func (r *GenreRepository) Delete(genre *models.Genre) error {
	return config.DB.Delete(genre).Error
}