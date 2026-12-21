package services

import (
	"time"

	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/dto"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/repositories"
)

type MovieService struct {
	movieRepo *repositories.MovieRepository
}

func NewMovieService() *MovieService {
	return &MovieService{
		movieRepo: repositories.NewMovieRepository(),
	}
}

func (s *MovieService) Create(request dto.CreateMovieRequest) (*models.Movie, error) {

	releaseDate, err := time.Parse("2006-01-02", request.ReleaseDate)
	if err != nil {
		return nil, err
	}

	movie := models.Movie{
		Title:         request.Title,
		OriginalTitle: request.OriginalTitle,
		Overview:      request.Overview,
		ReleaseDate:   releaseDate,
		Runtime:       request.Runtime,
		PosterURL:     request.PosterURL,
		BackdropURL:   request.BackdropURL,
	}

	if err := s.movieRepo.Create(&movie); err != nil {
		return nil, err
	}

	return &movie, nil
}

func (s *MovieService) GetAll(
	search string,
	page int,
	limit int,
) ([]models.Movie, int64, error) {

	return s.movieRepo.GetAll(search, page, limit)
}

func (s *MovieService) GetByID(id string) (*models.Movie, error) {
	return s.movieRepo.GetByID(id)
}

func (s *MovieService) Update(id string, request dto.UpdateMovieRequest) (*models.Movie, error) {

	movie, err := s.movieRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	releaseDate, err := time.Parse("2006-01-02", request.ReleaseDate)
	if err != nil {
		return nil, err
	}

	movie.Title = request.Title
	movie.OriginalTitle = request.OriginalTitle
	movie.Overview = request.Overview
	movie.ReleaseDate = releaseDate
	movie.Runtime = request.Runtime
	movie.PosterURL = request.PosterURL
	movie.BackdropURL = request.BackdropURL

	if err := s.movieRepo.Update(movie); err != nil {
		return nil, err
	}

	return movie, nil
}

func (s *MovieService) Delete(id string) error {

	movie, err := s.movieRepo.GetByID(id)
	if err != nil {
		return err
	}

	return s.movieRepo.Delete(movie)
}