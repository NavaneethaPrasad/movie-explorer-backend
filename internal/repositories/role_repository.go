package repositories

import (
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/config"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
)

type RoleRepository struct{}

func NewRoleRepository() *RoleRepository {
	return &RoleRepository{}
}

func (r *RoleRepository) GetByID(id string) (*models.Role, error) {
	var role models.Role

	err := config.DB.
		Where("id = ?", id).
		First(&role).Error

	if err != nil {
		return nil, err
	}

	return &role, nil
}