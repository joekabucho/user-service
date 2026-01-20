package service

import (
	"context"
	"encoding/json"

	"internal/domain"
	"internal/kafka"
	"internal/repository"
)

type UserService struct {
	repo      repository.UserRepository
	producer *kafka.Producer
}

func NewUserService(repo repository.UserRepository, producer *kafka.Producer) *UserService {
	return &UserService{repo: repo, producer: producer}
}

func (s *UserService) GetUser(ctx context.Context, id string) (*domain.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if s.producer != nil {
		userJSON, _ := json.Marshal(user)
		_ = s.producer.Publish(ctx, []byte(id), userJSON)
	}

	return user, nil
}
