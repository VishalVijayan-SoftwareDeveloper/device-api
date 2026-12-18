package device

import (
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func setupTestRouter(repo Repository) *gin.Engine {
	gin.SetMode(gin.TestMode)
	gin.EnableJsonDecoderDisallowUnknownFields()

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	service := NewService(repo, nil)
	handler := NewHandler(service, logger)

	router := gin.New()

	api := router.Group("/api/v1")
	handler.RegisterRoutes(api)

	return router
}

func TestHandlerCreateDevice(t *testing.T) {
	repo := &mockRepository{}
	router := setupTestRouter(repo)

	body := `{
		"name": "Router",
		"brand": "Cisco",
		"state": "available"
	}`

	response := performRequest(router, http.MethodPost, "/api/v1/devices", body)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s",
			response.Code, response.Body.String())
	}

	var d Device

	if err := json.Unmarshal(response.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}

	if d.ID == uuid.Nil {
		t.Error("expected a device ID")
	}

	if d.Name != "Router" {
		t.Errorf("unexpected name: %s", d.Name)
	}

	if d.Brand != "Cisco" {
		t.Errorf("unexpected brand: %s", d.Brand)
	}

	if d.State != StateAvailable {
		t.Errorf("unexpected state: %s", d.State)
	}

	if d.CreatedAt.IsZero() {
		t.Error("expected creation time")
	}

	expectedLocation := "/api/v1/devices/" + d.ID.String()

	if response.Header().Get("Location") != expectedLocation {
		t.Error("incorrect Location header")
	}
}

func performRequest(router *gin.Engine, method string, path string, body string) *httptest.ResponseRecorder {

	req := httptest.NewRequest(
		method,
		path,
		strings.NewReader(body),
	)

	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	return recorder
}

func TestHandlerCreateInvalidDevice(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			"missing name",
			`{"brand":"Cisco","state":"available"}`,
		},
		{
			"missing brand",
			`{"name":"Router","state":"available"}`,
		},
		{
			"missing state",
			`{"name":"Router","brand":"Cisco"}`,
		},
		{
			"invalid state",
			`{"name":"Router","brand":"Cisco","state":"unknown"}`,
		},
		{
			"whitespace name",
			`{"name":" ","brand":"Cisco","state":"available"}`,
		},
		{
			"malformed JSON",
			`{"name":`,
		},
		{
			"unknown field",
			`{"name":"Router","brand":"Cisco","state":"available","extra":true}`,
		},
		{
			"empty request",
			`{}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRepository{}
			router := setupTestRouter(repo)

			response := performRequest(
				router,
				http.MethodPost,
				"/api/v1/devices",
				tt.body,
			)

			if response.Code != http.StatusBadRequest {
				t.Errorf("expected 400, got %d: %s",
					response.Code, response.Body.String())
			}

			if repo.device.ID != uuid.Nil {
				t.Error("invalid device was persisted")
			}
		})
	}
}

func TestHandlerGetDevice(t *testing.T) {
	d := Device{
		ID:        uuid.New(),
		Name:      "Router",
		Brand:     "Cisco",
		State:     StateAvailable,
		CreatedAt: time.Now().UTC(),
	}

	repo := &mockRepository{device: d}
	router := setupTestRouter(repo)

	response := performRequest(
		router,
		http.MethodGet,
		"/api/v1/devices/"+d.ID.String(),
		"",
	)

	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.Code)
	}

	var result Device

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	if result.ID != d.ID || result.Name != d.Name ||
		result.Brand != d.Brand || result.State != d.State ||
		!result.CreatedAt.Equal(d.CreatedAt) {
		t.Errorf("unexpected device: %+v", result)
	}
}

func TestHandlerGetDeviceErrors(t *testing.T) {
	router := setupTestRouter(&mockRepository{})

	tests := []struct {
		name string
		id   string
		want int
	}{
		{
			"invalid UUID",
			"invalid-id",
			http.StatusBadRequest,
		},
		{
			"device not found",
			uuid.NewString(),
			http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := performRequest(
				router,
				http.MethodGet,
				"/api/v1/devices/"+tt.id,
				"",
			)

			if response.Code != tt.want {
				t.Errorf("expected %d, got %d",
					tt.want, response.Code)
			}
		})
	}
}

func TestHandlerGetAllDevices(t *testing.T) {
	d := Device{
		ID:        uuid.New(),
		Name:      "Router",
		Brand:     "Cisco",
		State:     StateAvailable,
		CreatedAt: time.Now().UTC(),
	}

	router := setupTestRouter(
		&mockRepository{device: d},
	)

	response := performRequest(
		router,
		http.MethodGet,
		"/api/v1/devices",
		"",
	)

	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.Code)
	}

	var devices []Device

	if err := json.Unmarshal(response.Body.Bytes(), &devices); err != nil {
		t.Fatal(err)
	}

	if len(devices) != 1 {
		t.Fatalf("expected 1 device, got %d", len(devices))
	}

	if devices[0].ID != d.ID {
		t.Error("incorrect device returned")
	}
}

func TestHandlerInvalidFilters(t *testing.T) {
	router := setupTestRouter(&mockRepository{})

	paths := []string{
		"/api/v1/devices?state=unknown",
		"/api/v1/devices?state=",
		"/api/v1/devices?brand=",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			response := performRequest(
				router,
				http.MethodGet,
				path,
				"",
			)

			if response.Code != http.StatusBadRequest {
				t.Errorf("expected 400, got %d", response.Code)
			}
		})
	}
}

func TestHandlerUpdateDevice(t *testing.T) {
	d := Device{
		ID:        uuid.New(),
		Name:      "Router",
		Brand:     "Cisco",
		State:     StateAvailable,
		CreatedAt: time.Now().UTC(),
	}

	repo := &mockRepository{device: d}
	router := setupTestRouter(repo)

	body := `{
		"name": "Updated Router",
		"brand": "TP-Link",
		"state": "inactive"
	}`

	response := performRequest(
		router,
		http.MethodPut,
		"/api/v1/devices/"+d.ID.String(),
		body,
	)

	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s",
			response.Code, response.Body.String())
	}

	var updated Device

	if err := json.Unmarshal(response.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}

	if updated.Name != "Updated Router" {
		t.Error("name was not updated")
	}

	if updated.Brand != "TP-Link" {
		t.Error("brand was not updated")
	}

	if updated.State != StateInactive {
		t.Error("state was not updated")
	}

	if updated.ID != d.ID {
		t.Error("device ID changed")
	}

	if !updated.CreatedAt.Equal(d.CreatedAt) {
		t.Error("creation time changed")
	}
}

func TestHandlerPartialUpdate(t *testing.T) {
	d := Device{
		ID:        uuid.New(),
		Name:      "Router",
		Brand:     "Cisco",
		State:     StateAvailable,
		CreatedAt: time.Now().UTC(),
	}

	repo := &mockRepository{device: d}
	router := setupTestRouter(repo)

	response := performRequest(
		router,
		http.MethodPatch,
		"/api/v1/devices/"+d.ID.String(),
		`{"state":"in-use"}`,
	)

	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.Code)
	}

	var updated Device

	if err := json.Unmarshal(response.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}

	if updated.State != StateInUse {
		t.Error("state was not updated")
	}

	if updated.Name != d.Name {
		t.Error("name should remain unchanged")
	}

	if updated.Brand != d.Brand {
		t.Error("brand should remain unchanged")
	}

	if !updated.CreatedAt.Equal(d.CreatedAt) {
		t.Error("creation time should remain unchanged")
	}
}

func TestHandlerUpdateRestrictions(t *testing.T) {
	tests := []struct {
		name   string
		method string
		state  State
		body   string
		want   int
	}{
		{
			"cannot rename in-use device",
			http.MethodPatch,
			StateInUse,
			`{"name":"New Router"}`,
			http.StatusConflict,
		},
		{
			"cannot change brand of in-use device",
			http.MethodPatch,
			StateInUse,
			`{"brand":"TP-Link"}`,
			http.StatusConflict,
		},
		{
			"cannot change creation time",
			http.MethodPatch,
			StateAvailable,
			`{"created_at":"2020-01-01T00:00:00Z"}`,
			http.StatusBadRequest,
		},
		{
			"cannot change ID",
			http.MethodPatch,
			StateAvailable,
			`{"id":"123"}`,
			http.StatusBadRequest,
		},
		{
			"invalid state",
			http.MethodPatch,
			StateAvailable,
			`{"state":"unknown"}`,
			http.StatusBadRequest,
		},
		{
			"empty patch",
			http.MethodPatch,
			StateAvailable,
			`{}`,
			http.StatusBadRequest,
		},
		{
			"incomplete full update",
			http.MethodPut,
			StateAvailable,
			`{"name":"Router"}`,
			http.StatusBadRequest,
		},
		{
			"malformed patch",
			http.MethodPatch,
			StateAvailable,
			`{"state":`,
			http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Device{
				ID:        uuid.New(),
				Name:      "Router",
				Brand:     "Cisco",
				State:     tt.state,
				CreatedAt: time.Now().UTC(),
			}

			repo := &mockRepository{device: d}
			router := setupTestRouter(repo)

			response := performRequest(
				router,
				tt.method,
				"/api/v1/devices/"+d.ID.String(),
				tt.body,
			)

			if response.Code != tt.want {
				t.Errorf("expected %d, got %d: %s",
					tt.want, response.Code,
					response.Body.String())
			}

			if repo.device != d {
				t.Error("rejected update modified the device")
			}
		})
	}
}

func TestHandlerDeleteDevice(t *testing.T) {
	tests := []struct {
		name  string
		state State
		want  int
	}{
		{
			"delete available device",
			StateAvailable,
			http.StatusNoContent,
		},
		{
			"delete inactive device",
			StateInactive,
			http.StatusNoContent,
		},
		{
			"cannot delete in-use device",
			StateInUse,
			http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Device{
				ID:        uuid.New(),
				Name:      "Router",
				Brand:     "Cisco",
				State:     tt.state,
				CreatedAt: time.Now().UTC(),
			}

			repo := &mockRepository{device: d}
			router := setupTestRouter(repo)

			response := performRequest(
				router,
				http.MethodDelete,
				"/api/v1/devices/"+d.ID.String(),
				"",
			)

			if response.Code != tt.want {
				t.Errorf("expected %d, got %d",
					tt.want, response.Code)
			}

			if tt.want == http.StatusNoContent {
				if repo.device.ID != uuid.Nil {
					t.Error("device was not deleted")
				}

				if response.Body.Len() != 0 {
					t.Error("expected empty response body")
				}
			} else {
				if repo.device != d {
					t.Error("rejected deletion modified device")
				}
			}
		})
	}
}

func TestHandlerInternalServerError(t *testing.T) {
	repo := &mockRepository{
		createErr: errors.New("database connection failed"),
	}

	router := setupTestRouter(repo)

	response := performRequest(
		router,
		http.MethodPost,
		"/api/v1/devices",
		`{"name":"Router","brand":"Cisco","state":"available"}`,
	)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", response.Code)
	}

	var result ErrorResponse

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	if result.Error != "internal server error" {
		t.Errorf("unexpected error message: %s", result.Error)
	}
}
