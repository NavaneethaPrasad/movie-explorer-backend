package services

import (
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/dto"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/repositories"
)

type MoviePersonService struct {
	movieRepo       *repositories.MovieRepository
	personRepo      *repositories.PersonRepository
	roleRepo        *repositories.RoleRepository
	moviePersonRepo *repositories.MoviePersonRepository
}

func NewMoviePersonService() *MoviePersonService {
	return &MoviePersonService{
		movieRepo: repositories.NewMovieRepository(),
		personRepo: repositories.NewPersonRepository(),
		roleRepo: repositories.NewRoleRepository(),
		moviePersonRepo: repositories.NewMoviePersonRepository(),
	}
}

func (s *MoviePersonService) AssignPerson(
	movieID string,
	req dto.AssignPersonRequest,
) error {

	if _, err := s.movieRepo.GetByID(movieID); err != nil {
		return err
	}

	if _, err := s.personRepo.GetByID(req.PersonID); err != nil {
		return err
	}

	if _, err := s.roleRepo.GetByID(req.RoleID); err != nil {
		return err
	}

	return s.moviePersonRepo.AssignPerson(
		movieID,
		req.PersonID,
		req.RoleID,
	)
}