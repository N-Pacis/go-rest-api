package service

import (
	"errors"
	"go-rest-api/internal/model"
	"go-rest-api/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(u *model.User) (*model.User, error) {
	if u.FirstName == "" || u.LastName == "" || u.Email == "" {
		return nil, errors.New("missing required fields")
	}
	return s.repo.Create(u)
}

func (s *UserService) GetAllUsers() ([]model.User, error) {
	return s.repo.GetAll()
}

func (s *UserService) GetUserByID(id int) (*model.User, error) {
	if id <= 0 {
		return nil, errors.New("invalid id")
	}
	return s.repo.GetByID(id)
}
