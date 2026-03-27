package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"redis-golang/internal/models"
	"redis-golang/internal/repository"
	"redis-golang/internal/services"
)

// ---- mock repository -------------------------------------------------------

type mockUserRepo struct {
	store map[string]*models.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{store: make(map[string]*models.User)}
}

func (m *mockUserRepo) Create(_ context.Context, user *models.User) error {
	m.store[user.ID] = user
	return nil
}

func (m *mockUserRepo) FindByID(_ context.Context, id string) (*models.User, error) {
	u, ok := m.store[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return u, nil
}

func (m *mockUserRepo) FindAll(_ context.Context) ([]models.User, error) {
	list := make([]models.User, 0, len(m.store))
	for _, u := range m.store {
		list = append(list, *u)
	}
	return list, nil
}

func (m *mockUserRepo) Delete(_ context.Context, id string) error {
	if _, ok := m.store[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.store, id)
	return nil
}

// ---- helpers ---------------------------------------------------------------

func newService() services.UserService {
	return services.NewUserService(newMockUserRepo())
}

// ---- tests -----------------------------------------------------------------

func TestCreateUser_Success(t *testing.T) {
	svc := newService()
	req := &models.CreateUserRequest{Name: "Alice", Email: "alice@example.com"}

	user, err := svc.CreateUser(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if user.ID == "" {
		t.Error("expected a non-empty ID")
	}
	if user.Name != req.Name {
		t.Errorf("expected name %q, got %q", req.Name, user.Name)
	}
	if user.Email != req.Email {
		t.Errorf("expected email %q, got %q", req.Email, user.Email)
	}
	if user.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestCreateUser_ValidationError_MissingName(t *testing.T) {
	svc := newService()
	req := &models.CreateUserRequest{Name: "", Email: "alice@example.com"}

	_, err := svc.CreateUser(context.Background(), req)
	if err == nil {
		t.Fatal("expected a validation error, got nil")
	}
	if !errors.Is(err, services.ErrValidation) {
		t.Errorf("expected ErrValidation, got: %v", err)
	}
}

func TestCreateUser_ValidationError_InvalidEmail(t *testing.T) {
	svc := newService()
	req := &models.CreateUserRequest{Name: "Bob", Email: "not-an-email"}

	_, err := svc.CreateUser(context.Background(), req)
	if err == nil {
		t.Fatal("expected a validation error, got nil")
	}
	if !errors.Is(err, services.ErrValidation) {
		t.Errorf("expected ErrValidation, got: %v", err)
	}
}

func TestGetUserByID_NotFound(t *testing.T) {
	svc := newService()

	_, err := svc.GetUserByID(context.Background(), "nonexistent-id")
	if !errors.Is(err, services.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestGetUserByID_Success(t *testing.T) {
	svc := newService()
	created, _ := svc.CreateUser(context.Background(), &models.CreateUserRequest{
		Name:  "Charlie",
		Email: "charlie@example.com",
	})

	found, err := svc.GetUserByID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if found.ID != created.ID {
		t.Errorf("ID mismatch: want %q got %q", created.ID, found.ID)
	}
}

func TestGetAllUsers(t *testing.T) {
	svc := newService()

	for i := 0; i < 3; i++ {
		_, _ = svc.CreateUser(context.Background(), &models.CreateUserRequest{
			Name:  "User",
			Email: "user@example.com",
		})
	}

	users, err := svc.GetAllUsers(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(users) != 3 {
		t.Errorf("expected 3 users, got %d", len(users))
	}
}

func TestDeleteUser_Success(t *testing.T) {
	svc := newService()
	user, _ := svc.CreateUser(context.Background(), &models.CreateUserRequest{
		Name:  "Dave",
		Email: "dave@example.com",
	})

	if err := svc.DeleteUser(context.Background(), user.ID); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	_, err := svc.GetUserByID(context.Background(), user.ID)
	if !errors.Is(err, services.ErrNotFound) {
		t.Errorf("expected ErrNotFound after deletion, got: %v", err)
	}
}

func TestDeleteUser_NotFound(t *testing.T) {
	svc := newService()

	err := svc.DeleteUser(context.Background(), "ghost-id")
	if !errors.Is(err, services.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

// Ensure CreatedAt is always UTC.
func TestCreateUser_CreatedAtUTC(t *testing.T) {
	svc := newService()
	user, _ := svc.CreateUser(context.Background(), &models.CreateUserRequest{
		Name:  "Eva",
		Email: "eva@example.com",
	})

	if user.CreatedAt.Location() != time.UTC {
		t.Errorf("expected CreatedAt in UTC, got %v", user.CreatedAt.Location())
	}
}
