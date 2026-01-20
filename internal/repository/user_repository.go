package repository

import (
	"context"
	"errors"

	"internal/domain"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	GetByID(ctx context.Context, id string) (*domain.User, error)
}

type InMemoryUserRepo struct {
	data map[string]domain.User
}

func NewInMemoryUserRepo() *InMemoryUserRepo {
	return &InMemoryUserRepo{
		data: map[string]domain.User{
			"1": {ID: "1", Name: "Joseph Kabucho", Email: "joe@example.com"},
		},
	}
}

func (r *InMemoryUserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	user, ok := r.data[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return &user, nil
}
