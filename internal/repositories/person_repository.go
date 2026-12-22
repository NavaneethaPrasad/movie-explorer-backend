package repositories

import (
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/config"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
)

type PersonRepository struct{}

func NewPersonRepository() *PersonRepository {
	return &PersonRepository{}
}

func (r *PersonRepository) Create(person *models.Person) error {
	return config.DB.Create(person).Error
}

func (r *PersonRepository) GetAll() ([]models.Person, error) {
	var people []models.Person

	err := config.DB.Find(&people).Error
	if err != nil {
		return nil, err
	}

	return people, nil
}

func (r *PersonRepository) GetByID(id string) (*models.Person, error) {
	var person models.Person

	err := config.DB.Where("id = ?", id).First(&person).Error
	if err != nil {
		return nil, err
	}

	return &person, nil
}

func (r *PersonRepository) Update(person *models.Person) error {
	return config.DB.Save(person).Error
}

func (r *PersonRepository) Delete(person *models.Person) error {
	return config.DB.Delete(person).Error
}