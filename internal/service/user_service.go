package service

import (
	"context"

	"github.com/leeeeeoy/go-docker/ent"
	"github.com/leeeeeoy/go-docker/internal/repository"
)

type UserService interface {
	CreateUser(ctx context.Context, name, email, password string) (*ent.User, error)
	GetUserByID(ctx context.Context, id int) (*ent.User, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) CreateUser(ctx context.Context, name, email, password string) (*ent.User, error) {
	return s.repo.CreateUser(ctx, name, email, password)
}

func (s *userService) GetUserByID(ctx context.Context, id int) (*ent.User, error) {
	return s.repo.GetUserByID(ctx, id)
}
