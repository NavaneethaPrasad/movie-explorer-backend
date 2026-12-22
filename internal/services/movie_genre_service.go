package services

import (
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/dto"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/repositories"
)

type MovieGenreService struct {
	movieRepo      *repositories.MovieRepository
	genreRepo      *repositories.GenreRepository
	movieGenreRepo *repositories.MovieGenreRepository
}

func NewMovieGenreService() *MovieGenreService {
	return &MovieGenreService{
		movieRepo:      repositories.NewMovieRepository(),
		genreRepo:      repositories.NewGenreRepository(),
		movieGenreRepo: repositories.NewMovieGenreRepository(),
	}
}

func (s *MovieGenreService) AssignGenres(movieID string, req dto.AssignGenresRequest) error {

	_, err := s.movieRepo.GetByID(movieID)
	if err != nil {
		return err
	}

	for _, genreID := range req.GenreIDs {
		_, err := s.genreRepo.GetByID(genreID)
		if err != nil {
			return err
		}
	}

	return s.movieGenreRepo.ReplaceGenres(movieID, req.GenreIDs)
}