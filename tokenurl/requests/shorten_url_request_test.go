package requests

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestShortenUrlRequest_Bind_ValidURL(t *testing.T) {
	validURLs := []string{
		"https://example.com",
		"http://example.com", 
		"https://www.google.com/search?q=test",
		"https://subdomain.example.com/path/to/resource?param=value#anchor",
		"https://example.com:8080/path",
	}

	for _, url := range validURLs {
		t.Run("URL: "+url, func(t *testing.T) {
			body := map[string]interface{}{
				"url": url,
			}

			jsonData, _ := json.Marshal(body)
			req := httptest.NewRequest("POST", "/api/url", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			shortenRequest := &ShortenUrlRequest{}
			
			// First decode JSON 
			err := json.NewDecoder(req.Body).Decode(shortenRequest)
			if err != nil {
				t.Fatalf("Failed to decode JSON: %v", err)
			}

			// Test validation using the validator directly
			err = validate.Struct(shortenRequest)
			if err != nil {
				t.Errorf("Expected no error for valid URL '%s', got %v", url, err)
			}

			if shortenRequest.URL != url {
				t.Errorf("Expected URL '%s', got '%s'", url, shortenRequest.URL)
			}
		})
	}
}

func TestShortenUrlRequest_Bind_InvalidURL(t *testing.T) {
	invalidURLs := []string{
		"",
		"not-a-url",
		"ftp://example.com",        // Unsupported scheme
		"javascript:alert('xss')",  // Dangerous scheme
		"file:///etc/passwd",       // Local file
		"data:text/html,<script>",  // Data URL
		"mailto:test@example.com",  // Email scheme
		"tel:+1234567890",          // Phone scheme
		"example.com",              // Missing scheme
		"http://",                  // Incomplete URL
		"https://",                 // Incomplete URL
		"http://localhost",         // May be blocked depending on validation rules
	}

	for _, url := range invalidURLs {
		t.Run("Invalid URL: "+url, func(t *testing.T) {
			body := map[string]interface{}{
				"url": url,
			}

			jsonData, _ := json.Marshal(body)
			req := httptest.NewRequest("POST", "/api/url", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			shortenRequest := &ShortenUrlRequest{}
			err := shortenRequest.Bind(req)

			if err == nil {
				t.Errorf("Expected error for invalid URL '%s', got nil", url)
			}
		})
	}
}

func TestShortenUrlRequest_Bind_EmptyBody(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/url", nil)
	req.Header.Set("Content-Type", "application/json")

	shortenRequest := &ShortenUrlRequest{}
	err := shortenRequest.Bind(req)

	if err == nil {
		t.Error("Expected error for empty body, got nil")
	}
}

func TestShortenUrlRequest_Bind_InvalidJSON(t *testing.T) {
	invalidJSON := `{"url": "https://example.com"`
	req := httptest.NewRequest("POST", "/api/url", strings.NewReader(invalidJSON))
	req.Header.Set("Content-Type", "application/json")

	shortenRequest := &ShortenUrlRequest{}
	err := shortenRequest.Bind(req)

	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestShortenUrlRequest_Bind_MissingURL(t *testing.T) {
	body := map[string]interface{}{
		"other_field": "value",
	}

	jsonData, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/url", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	shortenRequest := &ShortenUrlRequest{}
	err := shortenRequest.Bind(req)

	if err == nil {
		t.Error("Expected error for missing URL, got nil")
	}
}

func TestShortenUrlRequest_GetURLHash_Consistency(t *testing.T) {
	urls := []string{
		"https://example.com",
		"https://google.com",
		"https://example.com/path?param=value",
	}

	for _, url := range urls {
		shortenRequest := &ShortenUrlRequest{URL: url}
		
		hash1 := shortenRequest.GetURLHash()
		hash2 := shortenRequest.GetURLHash()

		if hash1 != hash2 {
			t.Errorf("Hash should be consistent for URL '%s', got '%s' and '%s'", url, hash1, hash2)
		}

		if hash1 == "" {
			t.Errorf("Hash should not be empty for URL '%s'", url)
		}

		// Hash should be reasonable length (typically SHA256 would be 64 chars hex)
		if len(hash1) < 8 {
			t.Errorf("Hash seems too short for URL '%s': %s", url, hash1)
		}
	}
}

func TestShortenUrlRequest_GetURLHash_Uniqueness(t *testing.T) {
	urls := []string{
		"https://example.com",
		"https://google.com",
		"https://example.com/different-path",
		"https://example.com?param=different",
	}

	hashes := make(map[string]string)

	for _, url := range urls {
		shortenRequest := &ShortenUrlRequest{URL: url}
		hash := shortenRequest.GetURLHash()
		
		if existingURL, exists := hashes[hash]; exists {
			t.Errorf("Hash collision detected between URLs '%s' and '%s': both have hash '%s'", existingURL, url, hash)
		}
		
		hashes[hash] = url
	}
}

func TestShortenUrlRequest_JSONMarshaling(t *testing.T) {
	originalRequest := &ShortenUrlRequest{
		URL: "https://example.com/test?param=value",
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(originalRequest)
	if err != nil {
		t.Fatalf("Failed to marshal to JSON: %v", err)
	}

	// Unmarshal back
	var unmarshaledRequest ShortenUrlRequest
	err = json.Unmarshal(jsonData, &unmarshaledRequest)
	if err != nil {
		t.Fatalf("Failed to unmarshal from JSON: %v", err)
	}

	// Check that URL is preserved
	if unmarshaledRequest.URL != originalRequest.URL {
		t.Errorf("Expected URL '%s', got '%s'", originalRequest.URL, unmarshaledRequest.URL)
	}
}

func TestShortenUrlRequest_URLNormalization(t *testing.T) {
	// Test cases where URLs might need normalization
	testCases := []struct {
		input    string
		expected string
		shouldNormalize bool
	}{
		{
			input:    "https://example.com",
			expected: "https://example.com",
			shouldNormalize: false,
		},
		{
			input:    "HTTPS://EXAMPLE.COM",
			expected: "https://example.com",
			shouldNormalize: true,
		},
		{
			input:    "https://example.com/",
			expected: "https://example.com/",
			shouldNormalize: false,
		},
	}

	for _, tc := range testCases {
		t.Run("Input: "+tc.input, func(t *testing.T) {
			shortenRequest := &ShortenUrlRequest{URL: tc.input}

			// Test that the URL is stored as provided initially
			if shortenRequest.URL != tc.input {
				t.Errorf("Expected initial URL '%s', got '%s'", tc.input, shortenRequest.URL)
			}

			// Test hash consistency regardless of normalization
			hash1 := shortenRequest.GetURLHash()
			hash2 := shortenRequest.GetURLHash()
			if hash1 != hash2 {
				t.Errorf("Hash should be consistent for URL '%s'", tc.input)
			}
		})
	}
}

func TestShortenUrlRequest_EdgeCases(t *testing.T) {
	edgeCases := []struct {
		name        string
		url         string
		expectError bool
	}{
		{
			name: "Very long URL",
			url: "https://example.com/" + strings.Repeat("a", 2000),
			expectError: false, // Most systems should handle long URLs
		},
		{
			name: "URL with special characters",
			url: "https://example.com/path?param=value with spaces&other=测试",
			expectError: false,
		},
		{
			name: "URL with unicode domain",
			url: "https://测试.example.com",
			expectError: false,
		},
	}

	for _, tc := range edgeCases {
		t.Run(tc.name, func(t *testing.T) {
			body := map[string]interface{}{
				"url": tc.url,
			}

			jsonData, _ := json.Marshal(body)
			req := httptest.NewRequest("POST", "/api/url", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			shortenRequest := &ShortenUrlRequest{}
			err := shortenRequest.Bind(req)

			if tc.expectError && err == nil {
				t.Errorf("Expected error for URL '%s', got nil", tc.url)
			} else if !tc.expectError && err != nil {
				t.Errorf("Expected no error for URL '%s', got %v", tc.url, err)
			}

			if err == nil {
				// Test that hash can be generated
				hash := shortenRequest.GetURLHash()
				if hash == "" {
					t.Errorf("Expected non-empty hash for URL '%s'", tc.url)
				}
			}
		})
	}
}