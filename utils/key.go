package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// GenerateRandomKey generates a random key of the specified length in bytes.
// The default length is 32 bytes, which produces a 64-character hex string.
func GenerateRandomKey(length ...int) (string, error) {
	keyLength := 32 // Default to 32 bytes
	if len(length) > 0 && length[0] > 0 {
		keyLength = length[0]
	}

	bytes := make([]byte, keyLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random key: %w", err)
	}

	return hex.EncodeToString(bytes), nil
}

func DecodeKey(key string) []byte {
	bytes, _ := hex.DecodeString(key)

	return bytes
}
