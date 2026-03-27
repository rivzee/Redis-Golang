package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
	"redis-golang/internal/handlers"
	"redis-golang/internal/middleware"
	"redis-golang/internal/models"
	"redis-golang/internal/repository"
	"redis-golang/internal/services"
	"redis-golang/internal/tracker"
	"redis-golang/routes"
)

// ---- stub tracking service -------------------------------------------------

type stubTrackingService struct{}

func (s *stubTrackingService) Record(_ context.Context, _ *models.TrackingLog) error { return nil }
func (s *stubTrackingService) GetLogs(_ context.Context, _ int64) ([]models.TrackingLog, error) {
	return nil, nil
}

// ---- stub health service ---------------------------------------------------

type stubHealthService struct{}

func (s *stubHealthService) CheckRedis(_ context.Context) error { return nil }

// ---- in-memory user repo ---------------------------------------------------

type memUserRepo struct {
	store map[string]*models.User
}

func newMemUserRepo() *memUserRepo { return &memUserRepo{store: make(map[string]*models.User)} }

func (m *memUserRepo) Create(_ context.Context, u *models.User) error {
	m.store[u.ID] = u
	return nil
}
func (m *memUserRepo) FindByID(_ context.Context, id string) (*models.User, error) {
	u, ok := m.store[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return u, nil
}
func (m *memUserRepo) FindAll(_ context.Context) ([]models.User, error) {
	list := make([]models.User, 0, len(m.store))
	for _, u := range m.store {
		list = append(list, *u)
	}
	return list, nil
}
func (m *memUserRepo) Delete(_ context.Context, id string) error {
	if _, ok := m.store[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.store, id)
	return nil
}

// ---- router factory --------------------------------------------------------

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	logger := zap.NewNop()
	repo := newMemUserRepo()
	userSvc := services.NewUserService(repo)
	trackingSvc := &stubTrackingService{}
	healthSvc := &stubHealthService{}

	return routes.NewRouter(routes.Dependencies{
		Logger:          logger,
		UserHandler:     handlers.NewUserHandler(userSvc),
		HealthHandler:   handlers.NewHealthHandler(healthSvc),
		TrackingHandler: handlers.NewTrackingHandler(trackingSvc),
		Tracker:         tracker.New(trackingSvc, logger),
	})
}

// ---- helper ----------------------------------------------------------------

func doRequest(t *testing.T, router http.Handler, method, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")

	// Inject a request ID so middleware doesn't panic.
	ctx := middleware.GetRequestID(req.Context())
	_ = ctx

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	return rr
}

// ---- tests -----------------------------------------------------------------

func TestHealthEndpoint(t *testing.T) {
	router := newTestRouter(t)
	rr := doRequest(t, router, http.MethodGet, "/health", nil)
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}

func TestCreateUser_Handler(t *testing.T) {
	router := newTestRouter(t)
	payload := map[string]string{"name": "Alice", "email": "alice@example.com"}
	rr := doRequest(t, router, http.MethodPost, "/users", payload)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d (body: %s)", rr.Code, rr.Body.String())
	}

	var resp handlers.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.Success {
		t.Errorf("expected success=true, got false")
	}
}

func TestCreateUser_Handler_InvalidEmail(t *testing.T) {
	router := newTestRouter(t)
	payload := map[string]string{"name": "Bob", "email": "bad-email"}
	rr := doRequest(t, router, http.MethodPost, "/users", payload)

	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d", rr.Code)
	}
}

func TestGetAllUsers_Handler_Empty(t *testing.T) {
	router := newTestRouter(t)
	rr := doRequest(t, router, http.MethodGet, "/users", nil)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}

func TestGetUserByID_Handler_NotFound(t *testing.T) {
	router := newTestRouter(t)
	rr := doRequest(t, router, http.MethodGet, "/users/nonexistent", nil)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rr.Code)
	}
}

func TestDeleteUser_Handler_NotFound(t *testing.T) {
	router := newTestRouter(t)
	rr := doRequest(t, router, http.MethodDelete, "/users/ghost", nil)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rr.Code)
	}
}

func TestCreateThenGetThenDeleteUser(t *testing.T) {
	router := newTestRouter(t)

	// Create
	payload := map[string]string{"name": "Carol", "email": "carol@example.com"}
	createRR := doRequest(t, router, http.MethodPost, "/users", payload)
	if createRR.Code != http.StatusCreated {
		t.Fatalf("create failed: %d %s", createRR.Code, createRR.Body.String())
	}

	var createResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	json.NewDecoder(createRR.Body).Decode(&createResp)
	id := createResp.Data.ID

	// Get
	getRR := doRequest(t, router, http.MethodGet, "/users/"+id, nil)
	if getRR.Code != http.StatusOK {
		t.Errorf("get failed: %d", getRR.Code)
	}

	// Delete
	delRR := doRequest(t, router, http.MethodDelete, "/users/"+id, nil)
	if delRR.Code != http.StatusOK {
		t.Errorf("delete failed: %d", delRR.Code)
	}

	// Confirm deleted
	getRR2 := doRequest(t, router, http.MethodGet, "/users/"+id, nil)
	if getRR2.Code != http.StatusNotFound {
		t.Errorf("expected 404 after deletion, got %d", getRR2.Code)
	}
}
