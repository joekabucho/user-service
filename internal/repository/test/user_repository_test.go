package test

import (
	"context"
	"testing"

	"internal/domain"
	"internal/repository"
)

func TestInMemoryUserRepo_GetByID(t *testing.T) {
	repo := repository.NewInMemoryUserRepo()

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
			got, err := repo.GetByID(context.Background(), tt.id)

			if err != tt.wantErr {
				t.Errorf("GetByID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr != nil {
				return
			}

			if got.ID != tt.want.ID || got.Name != tt.want.Name || got.Email != tt.want.Email {
				t.Errorf("GetByID() got = %v, want %v", got, tt.want)
			}
		})
	}
}