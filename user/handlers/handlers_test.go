package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestRegisterHandler_EmptyBody(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/users", nil)
	rr := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Post("/api/users", RegisterHandler)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnprocessableEntity && rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d or %d, got %d", http.StatusUnprocessableEntity, http.StatusBadRequest, rr.Code)
	}
}

func TestRegisterHandler_InvalidJSON(t *testing.T) {
	invalidJSON := `{"name": "test", "email": "test@example.com", "password"`
	req := httptest.NewRequest("POST", "/api/users", strings.NewReader(invalidJSON))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Post("/api/users", RegisterHandler)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnprocessableEntity && rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d or %d, got %d", http.StatusUnprocessableEntity, http.StatusBadRequest, rr.Code)
	}
}

func TestRegisterHandler_MissingFields(t *testing.T) {
	testCases := []struct {
		name string
		body map[string]interface{}
	}{
		{
			name: "Missing name",
			body: map[string]interface{}{
				"email":    "test@example.com",
				"password": "testpassword123",
				"timezone": "UTC",
			},
		},
		{
			name: "Missing email",
			body: map[string]interface{}{
				"name":     "Test User",
				"password": "testpassword123",
				"timezone": "UTC",
			},
		},
		{
			name: "Missing password",
			body: map[string]interface{}{
				"name":     "Test User",
				"email":    "test@example.com",
				"timezone": "UTC",
			},
		},
		{
			name: "Empty name",
			body: map[string]interface{}{
				"name":     "",
				"email":    "test@example.com",
				"password": "testpassword123",
				"timezone": "UTC",
			},
		},
		{
			name: "Empty email",
			body: map[string]interface{}{
				"name":     "Test User",
				"email":    "",
				"password": "testpassword123",
				"timezone": "UTC",
			},
		},
		{
			name: "Empty password",
			body: map[string]interface{}{
				"name":     "Test User",
				"email":    "test@example.com",
				"password": "",
				"timezone": "UTC",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			jsonData, _ := json.Marshal(tc.body)
			req := httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			router := chi.NewRouter()
			router.Post("/api/users", RegisterHandler)
			router.ServeHTTP(rr, req)

			// Should return validation error
			if rr.Code != http.StatusUnprocessableEntity && rr.Code != http.StatusBadRequest {
				t.Errorf("Expected status %d or %d, got %d", http.StatusUnprocessableEntity, http.StatusBadRequest, rr.Code)
			}
		})
	}
}

func TestRegisterHandler_InvalidEmail(t *testing.T) {
	invalidEmails := []string{
		"invalid-email",
		"@example.com",
		"test@",
		"test..test@example.com",
		"test@example",
	}

	for _, email := range invalidEmails {
		t.Run("Email: "+email, func(t *testing.T) {
			body := map[string]interface{}{
				"name":     "Test User",
				"email":    email,
				"password": "testpassword123",
				"timezone": "UTC",
			}

			jsonData, _ := json.Marshal(body)
			req := httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			router := chi.NewRouter()
			router.Post("/api/users", RegisterHandler)
			router.ServeHTTP(rr, req)

			// Should return validation error
			if rr.Code != http.StatusUnprocessableEntity && rr.Code != http.StatusBadRequest {
				t.Errorf("Expected status %d or %d for email %s, got %d", http.StatusUnprocessableEntity, http.StatusBadRequest, email, rr.Code)
			}
		})
	}
}

func TestRegisterHandler_WeakPassword(t *testing.T) {
	weakPasswords := []string{
		"123",         // Too short
		"password",    // Common password, no numbers
		"12345678",    // Only numbers
		"abc",         // Too short, only letters
	}

	for _, password := range weakPasswords {
		t.Run("Password: "+password, func(t *testing.T) {
			body := map[string]interface{}{
				"name":     "Test User",
				"email":    "test@example.com",
				"password": password,
				"timezone": "UTC",
			}

			jsonData, _ := json.Marshal(body)
			req := httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			router := chi.NewRouter()
			router.Post("/api/users", RegisterHandler)
			router.ServeHTTP(rr, req)

			// Should return validation error
			if rr.Code != http.StatusUnprocessableEntity && rr.Code != http.StatusBadRequest {
				t.Errorf("Expected status %d or %d for weak password, got %d", http.StatusUnprocessableEntity, http.StatusBadRequest, rr.Code)
			}
		})
	}
}

func TestLoginHandler_EmptyBody(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/auth/login", nil)
	rr := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Post("/api/auth/login", LoginHandler)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnprocessableEntity && rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d or %d, got %d", http.StatusUnprocessableEntity, http.StatusBadRequest, rr.Code)
	}
}

func TestLoginHandler_InvalidJSON(t *testing.T) {
	invalidJSON := `{"email": "test@example.com", "password"`
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(invalidJSON))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Post("/api/auth/login", LoginHandler)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnprocessableEntity && rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d or %d, got %d", http.StatusUnprocessableEntity, http.StatusBadRequest, rr.Code)
	}
}

func TestLoginHandler_MissingCredentials(t *testing.T) {
	testCases := []struct {
		name string
		body map[string]interface{}
	}{
		{
			name: "Missing email",
			body: map[string]interface{}{
				"password": "testpassword123",
			},
		},
		{
			name: "Missing password",
			body: map[string]interface{}{
				"email": "test@example.com",
			},
		},
		{
			name: "Empty email",
			body: map[string]interface{}{
				"email":    "",
				"password": "testpassword123",
			},
		},
		{
			name: "Empty password",
			body: map[string]interface{}{
				"email":    "test@example.com",
				"password": "",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			jsonData, _ := json.Marshal(tc.body)
			req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			router := chi.NewRouter()
			router.Post("/api/auth/login", LoginHandler)
			router.ServeHTTP(rr, req)

			// Should return validation error
			if rr.Code != http.StatusUnprocessableEntity && rr.Code != http.StatusBadRequest {
				t.Errorf("Expected status %d or %d, got %d", http.StatusUnprocessableEntity, http.StatusBadRequest, rr.Code)
			}
		})
	}
}

func TestLoginHandler_NoDatabase(t *testing.T) {
	body := map[string]interface{}{
		"email":    "test@example.com",
		"password": "testpassword123",
	}

	jsonData, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Post("/api/auth/login", LoginHandler)
	router.ServeHTTP(rr, req)

	// Should return internal server error due to missing database connection
	if rr.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}

func TestValidEmailFormat(t *testing.T) {
	validEmails := []string{
		"test@example.com",
		"user.name@domain.co.uk",
		"test+label@example.org",
		"123@example.com",
		"test@sub.domain.com",
	}

	for _, email := range validEmails {
		t.Run("Valid email: "+email, func(t *testing.T) {
			body := map[string]interface{}{
				"name":     "Test User",
				"email":    email,
				"password": "testpassword123",
				"timezone": "UTC",
			}

			jsonData, _ := json.Marshal(body)
			req := httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			router := chi.NewRouter()
			router.Post("/api/users", RegisterHandler)
			router.ServeHTTP(rr, req)

			// These should pass email validation (but may fail on other things like missing DB)
			// We're just checking that it's not a validation error for email format
			if rr.Code == http.StatusUnprocessableEntity {
				// Check if the error is specifically about email format
				responseBody := rr.Body.String()
				if strings.Contains(responseBody, "email") && strings.Contains(responseBody, "format") {
					t.Errorf("Valid email %s was rejected due to format", email)
				}
			}
		})
	}
}

func TestRequestContentType(t *testing.T) {
	body := map[string]interface{}{
		"name":     "Test User",
		"email":    "test@example.com",
		"password": "testpassword123",
		"timezone": "UTC",
	}

	jsonData, _ := json.Marshal(body)

	testCases := []struct {
		name        string
		contentType string
		expectError bool
	}{
		{"JSON content type", "application/json", false},
		{"JSON with charset", "application/json; charset=utf-8", false},
		{"No content type", "", true},
		{"Wrong content type", "text/plain", true},
		{"XML content type", "application/xml", true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(jsonData))
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			rr := httptest.NewRecorder()

			router := chi.NewRouter()
			router.Post("/api/users", RegisterHandler)
			router.ServeHTTP(rr, req)

			if tc.expectError {
				if rr.Code != http.StatusUnprocessableEntity && rr.Code != http.StatusBadRequest {
					t.Errorf("Expected error status for content type '%s', got %d", tc.contentType, rr.Code)
				}
			} else {
				// Should not fail due to content type (may fail for other reasons like missing DB)
				if rr.Code == http.StatusUnsupportedMediaType {
					t.Errorf("Unexpected content type error for '%s'", tc.contentType)
				}
			}
		})
	}
}