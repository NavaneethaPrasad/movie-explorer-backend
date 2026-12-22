package repositories

import (
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/config"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	var user models.User

	err := config.DB.
		Where("email = ?", email).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) Create(user *models.User) error {
	return config.DB.Create(user).Error
}

func (r *UserRepository) GetByID(id string) (*models.User, error) {
	var user models.User

	err := config.DB.
		Where("id = ?", id).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) GetAll() ([]models.User, error) {
	var users []models.User

	err := config.DB.
		Order("created_at DESC").
		Find(&users).Error

	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *UserRepository) Update(user *models.User) error {
	return config.DB.Save(user).Error
}

func (r *UserRepository) Delete(user *models.User) error {
	return config.DB.Delete(user).Error
}