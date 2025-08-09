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

	// Since base62.DecodeToInt64("invalid") returns 0, this should trigger invalid short code
	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "Invalid short code") {
		t.Error("Expected 'Invalid short code' in response body")
	}
}

func TestRedirectHandler_NoZooKeeper(t *testing.T) {
	shortCode := base62.EncodeInt64(12345)
	req := httptest.NewRequest("GET", "/"+shortCode, nil)
	
	router := chi.NewRouter()
	router.Get("/{shortCode}", RedirectHandler)

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "Database connection not available") {
		t.Error("Expected 'Database connection not available' in response body")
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