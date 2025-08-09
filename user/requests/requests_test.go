package requests

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestRegisterRequest_Bind_ValidData(t *testing.T) {
	body := map[string]interface{}{
		"email":                 "test@example.com",
		"password":              "testpassword123",
		"password_confirmation": "testpassword123",
		"name":                  "Test User",
		"timezone":              "UTC",
	}

	jsonData, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	registerRequest := &RegisterRequest{}
	
	// First, bind the JSON to the struct
	err := json.NewDecoder(req.Body).Decode(registerRequest)
	if err != nil {
		t.Fatalf("Failed to decode JSON: %v", err)
	}

	// Verify fields are set correctly
	if registerRequest.Email != "test@example.com" {
		t.Errorf("Expected email 'test@example.com', got '%s'", registerRequest.Email)
	}
	if registerRequest.Password != "testpassword123" {
		t.Errorf("Expected password 'testpassword123', got '%s'", registerRequest.Password)
	}
	if registerRequest.Name != "Test User" {
		t.Errorf("Expected name 'Test User', got '%s'", registerRequest.Name)
	}
	if registerRequest.Timezone != "UTC" {
		t.Errorf("Expected timezone 'UTC', got '%s'", registerRequest.Timezone)
	}
}

func TestRegisterRequest_ValidationErrors(t *testing.T) {
	testCases := []struct {
		name string
		body map[string]interface{}
	}{
		{
			name: "Missing email",
			body: map[string]interface{}{
				"password":              "testpassword123",
				"password_confirmation": "testpassword123",
				"name":                  "Test User",
				"timezone":              "UTC",
			},
		},
		{
			name: "Invalid email",
			body: map[string]interface{}{
				"email":                 "invalid-email",
				"password":              "testpassword123",
				"password_confirmation": "testpassword123",
				"name":                  "Test User",
				"timezone":              "UTC",
			},
		},
		{
			name: "Password too short",
			body: map[string]interface{}{
				"email":                 "test@example.com",
				"password":              "short",
				"password_confirmation": "short",
				"name":                  "Test User",
				"timezone":              "UTC",
			},
		},
		{
			name: "Password confirmation mismatch",
			body: map[string]interface{}{
				"email":                 "test@example.com",
				"password":              "testpassword123",
				"password_confirmation": "different",
				"name":                  "Test User",
				"timezone":              "UTC",
			},
		},
		{
			name: "Missing name",
			body: map[string]interface{}{
				"email":                 "test@example.com",
				"password":              "testpassword123",
				"password_confirmation": "testpassword123",
				"timezone":              "UTC",
			},
		},
		{
			name: "Name too short",
			body: map[string]interface{}{
				"email":                 "test@example.com",
				"password":              "testpassword123",
				"password_confirmation": "testpassword123",
				"name":                  "A",
				"timezone":              "UTC",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			jsonData, _ := json.Marshal(tc.body)
			req := httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			registerRequest := &RegisterRequest{}
			
			// Decode JSON
			err := json.NewDecoder(req.Body).Decode(registerRequest)
			if err != nil {
				t.Fatalf("Failed to decode JSON: %v", err)
			}

			// Test validation using the validator directly
			err = validate.Struct(registerRequest)
			if err == nil {
				t.Errorf("Expected validation error for %s, got nil", tc.name)
			}
		})
	}
}

func TestLoginRequest_Bind_ValidData(t *testing.T) {
	body := map[string]interface{}{
		"email":    "test@example.com",
		"password": "testpassword123",
	}

	jsonData, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	loginRequest := &LoginRequest{}
	
	// First, bind the JSON to the struct
	err := json.NewDecoder(req.Body).Decode(loginRequest)
	if err != nil {
		t.Fatalf("Failed to decode JSON: %v", err)
	}

	// Verify fields are set correctly
	if loginRequest.Email != "test@example.com" {
		t.Errorf("Expected email 'test@example.com', got '%s'", loginRequest.Email)
	}
	if loginRequest.Password != "testpassword123" {
		t.Errorf("Expected password 'testpassword123', got '%s'", loginRequest.Password)
	}
}

func TestLoginRequest_ValidationErrors(t *testing.T) {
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
			name: "Invalid email",
			body: map[string]interface{}{
				"email":    "invalid-email",
				"password": "testpassword123",
			},
		},
		{
			name: "Missing password",
			body: map[string]interface{}{
				"email": "test@example.com",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			jsonData, _ := json.Marshal(tc.body)
			req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			loginRequest := &LoginRequest{}
			
			// Decode JSON
			err := json.NewDecoder(req.Body).Decode(loginRequest)
			if err != nil {
				t.Fatalf("Failed to decode JSON: %v", err)
			}

			// Test validation using the validator directly
			err = validate.Struct(loginRequest)
			if err == nil {
				t.Errorf("Expected validation error for %s, got nil", tc.name)
			}
		})
	}
}

func TestRequest_JSONMarshaling(t *testing.T) {
	// Test RegisterRequest
	originalRegister := &RegisterRequest{
		Email:           "test@example.com",
		Password:        "testpassword123",
		PasswordConfirm: "testpassword123",
		Name:            "Test User",
		Timezone:        "UTC",
	}

	jsonData, err := json.Marshal(originalRegister)
	if err != nil {
		t.Fatalf("Failed to marshal RegisterRequest to JSON: %v", err)
	}

	var unmarshaledRegister RegisterRequest
	err = json.Unmarshal(jsonData, &unmarshaledRegister)
	if err != nil {
		t.Fatalf("Failed to unmarshal RegisterRequest from JSON: %v", err)
	}

	if unmarshaledRegister.Email != originalRegister.Email {
		t.Errorf("Expected email '%s', got '%s'", originalRegister.Email, unmarshaledRegister.Email)
	}

	// Test LoginRequest  
	originalLogin := &LoginRequest{
		Email:    "test@example.com",
		Password: "testpassword123",
	}

	jsonData, err = json.Marshal(originalLogin)
	if err != nil {
		t.Fatalf("Failed to marshal LoginRequest to JSON: %v", err)
	}

	var unmarshaledLogin LoginRequest
	err = json.Unmarshal(jsonData, &unmarshaledLogin)
	if err != nil {
		t.Fatalf("Failed to unmarshal LoginRequest from JSON: %v", err)
	}

	if unmarshaledLogin.Email != originalLogin.Email {
		t.Errorf("Expected email '%s', got '%s'", originalLogin.Email, unmarshaledLogin.Email)
	}
}