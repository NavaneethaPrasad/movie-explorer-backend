package repositories

import (
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/config"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
	"github.com/google/uuid"
)

type MoviePersonRepository struct{}

type MoviePersonDetails struct {
	ID   string
	Name string
	Role string
}

func NewMoviePersonRepository() *MoviePersonRepository {
	return &MoviePersonRepository{}
}

func (r *MoviePersonRepository) AssignPerson(
	movieID string,
	personID string,
	roleID string,
) error {

	record := models.MoviePerson{
		MovieID:  uuid.MustParse(movieID),
		PersonID: uuid.MustParse(personID),
		RoleID:   uuid.MustParse(roleID),
	}

	return config.DB.Create(&record).Error
}

func (r *MoviePersonRepository) GetPeopleByMovieID(movieID string) ([]MoviePersonDetails, error) {

	var people []MoviePersonDetails

	err := config.DB.
		Table("movie_people").
		Select(`
			people.id,
			people.name,
			roles.name AS role
		`).
		Joins("JOIN people ON people.id = movie_people.person_id").
		Joins("JOIN roles ON roles.id = movie_people.role_id").
		Where("movie_people.movie_id = ?", movieID).
		Scan(&people).Error

	if err != nil {
		return nil, err
	}

	return people, nil
}