package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"internal/domain"
	"internal/handler"
	"internal/repository"
	"internal/service"
)

func TestUserAPIIntegration(t *testing.T) {
	repo := repository.NewInMemoryUserRepo()
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)

	r := chi.NewRouter()
	r.Get("/users/{id}", h.GetUser)

	ts := httptest.NewServer(r)
	defer ts.Close()

	tests := []struct {
		name           string
		id             string
		expectedStatus int
		expectedUser   *domain.User
		expectError    bool
	}{
		{
			name:           "user found",
			id:             "1",
			expectedStatus: http.StatusOK,
			expectedUser:   &domain.User{ID: "1", Name: "Joseph Kabucho", Email: "joe@example.com"},
			expectError:    false,
		},
		{
			name:           "user not found",
			id:             "2",
			expectedStatus: http.StatusNotFound,
			expectedUser:   nil,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := ts.Client().Get(ts.URL + "/users/" + tt.id)
			if err != nil {
				t.Fatalf("failed to make request: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}

			if tt.expectError {
				return
			}

			var user domain.User
			if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
				t.Errorf("failed to decode response: %v", err)
			}

			if user.ID != tt.expectedUser.ID || user.Name != tt.expectedUser.Name || user.Email != tt.expectedUser.Email {
				t.Errorf("expected user %v, got %v", tt.expectedUser, user)
			}
		})
	}
}