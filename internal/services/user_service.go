package services

import (
	"errors"

	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/dto"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/repositories"
)

type UserService struct {
	userRepo *repositories.UserRepository
}

func NewUserService() *UserService {
	return &UserService{
		userRepo: repositories.NewUserRepository(),
	}
}

func (s *UserService) GetUsers() ([]dto.UserResponse, error) {

	users, err := s.userRepo.GetAll()
	if err != nil {
		return nil, err
	}

	var response []dto.UserResponse

	for _, user := range users {
		response = append(response, dto.UserResponse{
			ID:        user.ID.String(),
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Username:  user.Username,
			Email:     user.Email,
			Role:      user.Role,
		})
	}

	return response, nil
}

func (s *UserService) GetUserByID(id string) (*dto.UserResponse, error) {

	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	return &dto.UserResponse{
		ID:        user.ID.String(),
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
	}, nil
}

func (s *UserService) UpdateRole(id string, role string) error {

	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return err
	}

	if role != "ADMIN" && role != "USER" {
		return errors.New("invalid role")
	}

	user.Role = role

	return s.userRepo.Update(user)
}

func (s *UserService) DeleteUser(id string) error {

	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return err
	}

	return s.userRepo.Delete(user)
}