package services

import (
	"time"

	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/dto"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/repositories"
)

type MovieService struct {
	movieRepo *repositories.MovieRepository
	movieGenreRepo  *repositories.MovieGenreRepository
	moviePersonRepo *repositories.MoviePersonRepository
}

func NewMovieService() *MovieService {
	return &MovieService{
		movieRepo: repositories.NewMovieRepository(),
		movieGenreRepo:  repositories.NewMovieGenreRepository(),
		moviePersonRepo: repositories.NewMoviePersonRepository(),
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

func (s *MovieService) GetMovieDetails(id string) (*dto.MovieDetailsResponse, error) {

	movie, err := s.movieRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	genres, err := s.movieGenreRepo.GetGenresByMovieID(id)
	if err != nil {
		return nil, err
	}

	people, err := s.moviePersonRepo.GetPeopleByMovieID(id)
	if err != nil {
		return nil, err
	}

	response := &dto.MovieDetailsResponse{
		ID:            movie.ID.String(),
		Title:         movie.Title,
		OriginalTitle: movie.OriginalTitle,
		Overview:      movie.Overview,
		ReleaseDate:   movie.ReleaseDate.Format("2006-01-02"),
		Runtime:       movie.Runtime,
		PosterURL:     movie.PosterURL,
		BackdropURL:   movie.BackdropURL,

		Genres: []dto.GenreResponse{},
		People: []dto.PersonResponse{},
	}

	for _, genre := range genres {
		response.Genres = append(response.Genres, dto.GenreResponse{
			ID:   genre.ID.String(),
			Name: genre.Name,
		})
	}

	for _, person := range people {
		response.People = append(response.People, dto.PersonResponse{
			ID:   person.ID,
			Name: person.Name,
			Role: person.Role,
		})
	}

	return response, nil
}