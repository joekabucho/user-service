package test

import (
	"context"
	"testing"

	"internal/domain"
	"internal/repository"
	"internal/service"
)

type mockUserRepository struct {
	getByIDFunc func(ctx context.Context, id string) (*domain.User, error)
}

func (m *mockUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return m.getByIDFunc(ctx, id)
}

func TestUserService_GetUser(t *testing.T) {
	mockRepo := &mockUserRepository{
		getByIDFunc: func(ctx context.Context, id string) (*domain.User, error) {
			if id == "1" {
				return &domain.User{ID: "1", Name: "Joseph Kabucho", Email: "joe@example.com"}, nil
			}
			return nil, repository.ErrUserNotFound
		},
	}

	svc := service.NewUserService(mockRepo)

	tests := []struct {
		name    string
		id      string
		want    *domain.User
		wantErr error
	}{
		{
			name:    "user found",
			id:      "1",
			want:    &domain.User{ID: "1", Name: "Joseph Kabucho", Email: "joe@example.com"},
			wantErr: nil,
		},
		{
			name:    "user not found",
			id:      "2",
			want:    nil,
			wantErr: repository.ErrUserNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.GetUser(context.Background(), tt.id)

			if err != tt.wantErr {
				t.Errorf("GetUser() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr != nil {
				return
			}

			if got.ID != tt.want.ID || got.Name != tt.want.Name || got.Email != tt.want.Email {
				t.Errorf("GetUser() got = %v, want %v", got, tt.want)
			}
		})
	}
}