package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/mattheath/base62"
)

func TestCreateToken_ValidInput(t *testing.T) {
	userID := int64(12345)
	secret := []byte("test-secret-key-32-bytes-long!!!")
	duration := 24 * time.Hour

	token, err := CreateToken(secret, userID, duration)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if token == "" {
		t.Error("Expected non-empty token")
	}

	// Token should be a valid PASETO token (starts with v2.local.)
	if !strings.HasPrefix(token, "v2.local.") {
		t.Errorf("Expected token to start with 'v2.local.', got: %s", token[:20])
	}
}

func TestCreateToken_DifferentUserIDs(t *testing.T) {
	secret := []byte("test-secret-key-32-bytes-long!!!")
	duration := 24 * time.Hour
	userIDs := []int64{1, 100, 12345, 999999}

	tokens := make(map[int64]string)

	for _, userID := range userIDs {
		token, err := CreateToken(secret, userID, duration)
		if err != nil {
			t.Fatalf("Expected no error for userID %d, got %v", userID, err)
		}

		// Check that tokens are different for different user IDs
		tokens[userID] = token
	}

	// Verify all tokens are unique
	for i, userID1 := range userIDs {
		for j, userID2 := range userIDs {
			if i != j && tokens[userID1] == tokens[userID2] {
				t.Errorf("Expected different tokens for userID %d and %d, but got same token", userID1, userID2)
			}
		}
	}
}

func TestVerifyToken_ValidToken(t *testing.T) {
	userID := int64(12345)
	secret := []byte("test-secret-key-32-bytes-long!!!")
	duration := 24 * time.Hour

	// Generate a token
	token, err := CreateToken(secret, userID, duration)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Verify the token
	claims, err := VerifyToken(secret, token)
	if err != nil {
		t.Fatalf("Expected no error verifying token, got %v", err)
	}

	if claims == nil {
		t.Fatal("Expected claims to be non-nil")
	}

	if claims.UserID != userID {
		t.Errorf("Expected UserID %d, got %d", userID, claims.UserID)
	}

	// Check that expiration is in the future
	if time.Until(claims.ExpireAt) <= 0 {
		t.Error("Expected token to not be expired")
	}

	// Check that expiration is reasonable (should be around 24 hours from now)
	expectedDuration := 24 * time.Hour
	actualDuration := time.Until(claims.ExpireAt)
	if actualDuration < expectedDuration-time.Minute || actualDuration > expectedDuration+time.Minute {
		t.Errorf("Expected expiration around %v from now, got %v", expectedDuration, actualDuration)
	}
}

func TestVerifyToken_InvalidToken(t *testing.T) {
	secret := []byte("test-secret-key-32-bytes-long!!!")
	invalidTokens := []string{
		"",
		"invalid-token",
		"v2.local.invalid",
		"not-a-paseto-token",
	}

	for _, token := range invalidTokens {
		claims, err := VerifyToken(secret, token)
		if err == nil {
			t.Errorf("Expected error for invalid token '%s', got nil", token)
		}
		if claims != nil {
			t.Errorf("Expected nil claims for invalid token '%s', got %+v", token, claims)
		}
	}
}

func TestVerifyToken_WrongSecret(t *testing.T) {
	userID := int64(12345)
	correctSecret := []byte("correct-secret-key-32-bytes!!!!!")
	wrongSecret := []byte("wrong-secret-key-32-bytes-long!!!")
	duration := 24 * time.Hour

	// Generate token with correct secret
	token, err := CreateToken(correctSecret, userID, duration)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Try to verify with wrong secret
	claims, err := VerifyToken(wrongSecret, token)
	if err == nil {
		t.Error("Expected error when verifying with wrong secret, got nil")
	}
	if claims != nil {
		t.Errorf("Expected nil claims with wrong secret, got %+v", claims)
	}
}

func TestVerifyToken_ExpiredToken(t *testing.T) {
	userID := int64(12345)
	secret := []byte("test-secret-key-32-bytes-long!!!")
	duration := -1 * time.Hour // Create already expired token

	// Generate expired token
	token, err := CreateToken(secret, userID, duration)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Try to verify expired token
	claims, err := VerifyToken(secret, token)
	if err == nil {
		t.Error("Expected error for expired token, got nil")
	}
	if claims != nil {
		t.Errorf("Expected nil claims for expired token, got %+v", claims)
	}

	expectedErrorMsg := "token has expired"
	if !strings.Contains(err.Error(), expectedErrorMsg) {
		t.Errorf("Expected error message to contain '%s', got '%s'", expectedErrorMsg, err.Error())
	}
}

func TestTokenRoundTrip_MultipleUsers(t *testing.T) {
	secret := []byte("test-secret-key-32-bytes-long!!!")
	duration := 24 * time.Hour
	userIDs := []int64{1, 100, 12345, 999999, 1<<30} // Including large user ID

	for _, userID := range userIDs {
		// Generate token
		token, err := CreateToken(secret, userID, duration)
		if err != nil {
			t.Fatalf("Failed to generate token for userID %d: %v", userID, err)
		}

		// Verify token
		claims, err := VerifyToken(secret, token)
		if err != nil {
			t.Fatalf("Failed to verify token for userID %d: %v", userID, err)
		}

		// Check that we get back the original user ID
		if claims.UserID != userID {
			t.Errorf("Round-trip failed for userID %d: got %d", userID, claims.UserID)
		}
	}
}

func TestTokenClaims_Structure(t *testing.T) {
	userID := int64(12345)
	secret := []byte("test-secret-key-32-bytes-long!!!")
	duration := 24 * time.Hour

	token, err := CreateToken(secret, userID, duration)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	claims, err := VerifyToken(secret, token)
	if err != nil {
		t.Fatalf("Failed to verify token: %v", err)
	}

	// Test that all expected fields are present
	if claims.UserID == 0 {
		t.Error("Expected UserID to be set")
	}

	if claims.ExpireAt.IsZero() {
		t.Error("Expected ExpireAt to be set")
	}

	// Test that IssuedAt is reasonable (within last minute)
	if time.Since(claims.IssuedAt) > time.Minute {
		t.Errorf("Expected IssuedAt to be recent, got %v ago", time.Since(claims.IssuedAt))
	}

	if time.Until(claims.IssuedAt) > 0 {
		t.Error("Expected IssuedAt to be in the past")
	}
}

func TestHashToken(t *testing.T) {
	testTokens := []string{
		"v2.local.test-token",
		"another-token",
		"",
		"a very long token with lots of characters and symbols !@#$%^&*()",
	}

	for _, token := range testTokens {
		hash := HashToken(token)
		
		// Hash should always be 64 characters (SHA256 hex)
		if len(hash) != 64 {
			t.Errorf("Expected hash length 64 for token '%s', got %d", token, len(hash))
		}

		// Hash should be different for different tokens (except empty)
		for _, otherToken := range testTokens {
			if token != otherToken {
				otherHash := HashToken(otherToken)
				if hash == otherHash && token != "" && otherToken != "" {
					t.Errorf("Expected different hashes for different tokens '%s' and '%s'", token, otherToken)
				}
			}
		}

		// Same token should always produce same hash
		hash2 := HashToken(token)
		if hash != hash2 {
			t.Errorf("Expected consistent hash for token '%s'", token)
		}
	}
}

func TestBase62Compatibility(t *testing.T) {
	// Test that our user IDs work well with base62 encoding (used in URL shortening)
	testUserIDs := []int64{1, 123, 12345, 999999, 1<<20}

	for _, userID := range testUserIDs {
		// Encode with base62
		encoded := base62.EncodeInt64(userID)
		decoded := base62.DecodeToInt64(encoded)

		if decoded != userID {
			t.Errorf("Base62 round-trip failed for userID %d: encoded=%s, decoded=%d", userID, encoded, decoded)
		}

		// Test that we can generate and verify tokens for these user IDs
		secret := []byte("test-secret-key-32-bytes-long!!!")
		duration := 24 * time.Hour
		token, err := CreateToken(secret, userID, duration)
		if err != nil {
			t.Fatalf("Failed to generate token for userID %d: %v", userID, err)
		}

		claims, err := VerifyToken(secret, token)
		if err != nil {
			t.Fatalf("Failed to verify token for userID %d: %v", userID, err)
		}

		if claims.UserID != userID {
			t.Errorf("Token verification failed for userID %d: got %d", userID, claims.UserID)
		}
	}
}