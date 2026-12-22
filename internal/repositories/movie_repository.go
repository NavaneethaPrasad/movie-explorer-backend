package repositories

import (
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/config"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
)

type MovieRepository struct{}

func NewMovieRepository() *MovieRepository {
	return &MovieRepository{}
}

func (r *MovieRepository) Create(movie *models.Movie) error {
	return config.DB.Create(movie).Error
}

func (r *MovieRepository) GetAll(
	search string,
	page int,
	limit int,
) ([]models.Movie, int64, error) {

	var movies []models.Movie
	var total int64

	query := config.DB.Model(&models.Movie{})

	if search != "" {
		query = query.Where("LOWER(title) LIKE LOWER(?)", "%"+search+"%")
	}

	query.Count(&total)

	offset := (page - 1) * limit

	err := query.
		Offset(offset).
		Limit(limit).
		Find(&movies).Error

	if err != nil {
		return nil, 0, err
	}

	return movies, total, nil
}

func (r *MovieRepository) GetByID(id string) (*models.Movie, error) {
	var movie models.Movie

	err := config.DB.
		Where("id = ?", id).
		First(&movie).Error

	if err != nil {
		return nil, err
	}

	return &movie, nil
}

func (r *MovieRepository) Update(movie *models.Movie) error {
	return config.DB.Save(movie).Error
}

func (r *MovieRepository) Delete(movie *models.Movie) error {
	return config.DB.Delete(movie).Error
}