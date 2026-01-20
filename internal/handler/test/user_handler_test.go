package test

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

type mockUserService struct {
	getUserFunc func(ctx context.Context, id string) (*domain.User, error)
}

func (m *mockUserService) GetUser(ctx context.Context, id string) (*domain.User, error) {
	return m.getUserFunc(ctx, id)
}

func TestUserHandler_GetUser(t *testing.T) {
	mockSvc := &mockUserService{
		getUserFunc: func(ctx context.Context, id string) (*domain.User, error) {
			if id == "1" {
				return &domain.User{ID: "1", Name: "Joseph Kabucho", Email: "joe@example.com"}, nil
			}
			return nil, repository.ErrUserNotFound
		},
	}

	h := handler.NewUserHandler(mockSvc)

	tests := []struct {
		name           string
		id             string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "user found",
			id:             "1",
			expectedStatus: http.StatusOK,
			expectedBody:   `{"id":"1","name":"Joseph Kabucho","email":"joe@example.com"}` + "\n",
		},
		{
			name:           "user not found",
			id:             "2",
			expectedStatus: http.StatusNotFound,
			expectedBody:   "user not found\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/users/"+tt.id, nil)
			req = req.WithContext(context.Background())

			rr := httptest.NewRecorder()

			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", tt.id)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			h.GetUser(rr, req)

			if status := rr.Code; status != tt.expectedStatus {
				t.Errorf("handler returned wrong status code: got %v want %v", status, tt.expectedStatus)
			}

			if tt.expectedStatus == http.StatusOK {
				var got domain.User
				if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
					t.Errorf("failed to decode response body: %v", err)
				}

				expectedUser := domain.User{ID: "1", Name: "Joseph Kabucho", Email: "joe@example.com"}
				if got.ID != expectedUser.ID || got.Name != expectedUser.Name || got.Email != expectedUser.Email {
					t.Errorf("handler returned unexpected body: got %v want %v", got, expectedUser)
				}
			} else {
				if rr.Body.String() != tt.expectedBody {
					t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), tt.expectedBody)
				}
			}
		})
	}
}