package repository

import (
	"context"

	"github.com/leeeeeoy/go-docker/ent"
)

type UserRepository interface {
	CreateUser(ctx context.Context, name, email, password string) (*ent.User, error)
	GetUserByID(ctx context.Context, id int) (*ent.User, error)
}

type userRepository struct {
	client *ent.Client
}

func NewUserRepository(client *ent.Client) UserRepository {
	return &userRepository{client: client}
}

func (r *userRepository) CreateUser(ctx context.Context, name, email, password string) (*ent.User, error) {
	user, err := r.client.User.
		Create().
		SetName(name).
		SetEmail(email).
		SetPassword(password).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepository) GetUserByID(ctx context.Context, id int) (*ent.User, error) {
	user, err := r.client.User.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}
