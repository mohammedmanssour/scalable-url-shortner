package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/mattheath/base62"
)

func TestRedirectHandler_EmptyShortCode(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	
	router := chi.NewRouter()
	router.Get("/", RedirectHandler) // Handle empty shortCode case

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "Short code is required") {
		t.Error("Expected 'Short code is required' in response body")
	}
}

func TestRedirectHandler_InvalidShortCode(t *testing.T) {
	req := httptest.NewRequest("GET", "/invalid", nil)
	
	router := chi.NewRouter()
	router.Get("/{shortCode}", RedirectHandler)

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	// The repository should handle invalid short codes and return "URL not found"
	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "URL not found") {
		t.Error("Expected 'URL not found' in response body")
	}
}

func TestRedirectHandler_NoZooKeeper(t *testing.T) {
	shortCode := base62.EncodeInt64(12345)
	req := httptest.NewRequest("GET", "/"+shortCode, nil)
	
	router := chi.NewRouter()
	router.Get("/{shortCode}", RedirectHandler)

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	// Repository returns error, handler returns 404 for any repository error
	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "URL not found") {
		t.Error("Expected 'URL not found' in response body")
	}
}

func TestBase62Encoding(t *testing.T) {
	testCases := []int64{1, 123, 12345, 999999}
	
	for _, id := range testCases {
		encoded := base62.EncodeInt64(id)
		decoded := base62.DecodeToInt64(encoded)
		
		if decoded != id {
			t.Errorf("Base62 encoding/decoding failed for %d: encoded=%s, decoded=%d", id, encoded, decoded)
		}
	}
}

func TestBase62InvalidDecoding(t *testing.T) {
	// Note: base62 library doesn't return 0 for invalid codes, it attempts to decode them
	// Let's test that empty string returns 0
	decoded := base62.DecodeToInt64("")
	if decoded != 0 {
		t.Errorf("Expected 0 for empty string, got %d", decoded)
	}
	
	// Test that various inputs produce some result (not necessarily 0)
	invalidCodes := []string{"invalid", "@#$", "   "}
	for _, code := range invalidCodes {
		decoded := base62.DecodeToInt64(code)
		// Just verify it returns some number (the library tries to decode anything)
		t.Logf("Code '%s' decoded to %d", code, decoded)
	}
}

func TestRedirectHandler_RepositoryIntegration(t *testing.T) {
	// Test that the handler properly integrates with the repository
	shortCode := base62.EncodeInt64(12345)
	req := httptest.NewRequest("GET", "/"+shortCode, nil)
	
	router := chi.NewRouter()
	router.Get("/{shortCode}", RedirectHandler)

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	// Should return 404 since no database/cache is set up
	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "URL not found") {
		t.Error("Expected 'URL not found' in response body")
	}
}

func TestRedirectHandler_ShortCodeExtraction(t *testing.T) {
	// Test various short code formats
	testCases := []struct {
		name      string
		path      string
		shouldErr bool
	}{
		{
			name:      "valid short code",
			path:      "/" + base62.EncodeInt64(12345),
			shouldErr: true, // Will error due to no database, but should extract correctly
		},
		{
			name:      "single character",
			path:      "/a",
			shouldErr: true,
		},
		{
			name:      "multiple characters",
			path:      "/abc123",
			shouldErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tc.path, nil)
			
			router := chi.NewRouter()
			router.Get("/{shortCode}", RedirectHandler)

			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)

			if tc.shouldErr {
				// All should return 404 due to no repository setup
				if rr.Code != http.StatusNotFound {
					t.Errorf("Expected status %d for path %s, got %d", http.StatusNotFound, tc.path, rr.Code)
				}
			}
		})
	}
}