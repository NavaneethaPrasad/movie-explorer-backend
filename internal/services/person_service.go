package services

import (
	"time"

	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/dto"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/repositories"
)

type PersonService struct {
	personRepo *repositories.PersonRepository
}

func NewPersonService() *PersonService {
	return &PersonService{
		personRepo: repositories.NewPersonRepository(),
	}
}

func (s *PersonService) Create(req dto.CreatePersonRequest) (*models.Person, error) {

	var dob *time.Time

	if req.DateOfBirth != "" {
		parsedDate, err := time.Parse("2006-01-02", req.DateOfBirth)
		if err != nil {
			return nil, err
		}
		dob = &parsedDate
	}

	person := models.Person{
		Name:         req.Name,
		Biography:    req.Biography,
		DateOfBirth:  dob,
		ProfileImage: req.ProfileImage,
	}

	if err := s.personRepo.Create(&person); err != nil {
		return nil, err
	}

	return &person, nil
}

func (s *PersonService) GetAll() ([]models.Person, error) {
	return s.personRepo.GetAll()
}

func (s *PersonService) Update(id string, req dto.UpdatePersonRequest) (*models.Person, error) {

	person, err := s.personRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	var dob *time.Time

	if req.DateOfBirth != "" {
		parsedDate, err := time.Parse("2006-01-02", req.DateOfBirth)
		if err != nil {
			return nil, err
		}
		dob = &parsedDate
	}

	person.Name = req.Name
	person.Biography = req.Biography
	person.DateOfBirth = dob
	person.ProfileImage = req.ProfileImage

	if err := s.personRepo.Update(person); err != nil {
		return nil, err
	}

	return person, nil
}

func (s *PersonService) Delete(id string) error {

	person, err := s.personRepo.GetByID(id)
	if err != nil {
		return err
	}

	return s.personRepo.Delete(person)
}