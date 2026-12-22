package services

import (
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/dto"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/repositories"
)

type GenreService struct {
	genreRepo *repositories.GenreRepository
}

func NewGenreService() *GenreService {
	return &GenreService{
		genreRepo: repositories.NewGenreRepository(),
	}
}

func (s *GenreService) Create(req dto.CreateGenreRequest) (*models.Genre, error) {

	genre := models.Genre{
		Name: req.Name,
	}

	if err := s.genreRepo.Create(&genre); err != nil {
		return nil, err
	}

	return &genre, nil
}

func (s *GenreService) GetAll() ([]models.Genre, error) {
	return s.genreRepo.GetAll()
}

func (s *GenreService) Update(id string, req dto.UpdateGenreRequest) (*models.Genre, error) {

	genre, err := s.genreRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	genre.Name = req.Name

	if err := s.genreRepo.Update(genre); err != nil {
		return nil, err
	}

	return genre, nil
}

func (s *GenreService) Delete(id string) error {

	genre, err := s.genreRepo.GetByID(id)
	if err != nil {
		return err
	}

	return s.genreRepo.Delete(genre)
}