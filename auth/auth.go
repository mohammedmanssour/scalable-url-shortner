package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/o1egl/paseto"
	"golang.org/x/crypto/bcrypt"

	"mohammedmanssour.me/tinyurl/user/models"
	"mohammedmanssour.me/tinyurl/user/services"
	"mohammedmanssour.me/tinyurl/utils"
	"mohammedmanssour.me/tinyurl/zookeeper"
)

type TokenClaims struct {
	UserID   int64     `json:"user_id"`
	IssuedAt time.Time `json:"iat"`
	ExpireAt time.Time `json:"exp"`
}

func CreateToken(secretKey []byte, userID int64, duration time.Duration) (string, error) {
	now := time.Now()
	claims := TokenClaims{
		UserID:   userID,
		IssuedAt: now,
		ExpireAt: now.Add(duration),
	}

	token, err := paseto.NewV2().Encrypt(secretKey, claims, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create token: %w", err)
	}

	return token, nil
}

func VerifyToken(secretKey []byte, token string) (*TokenClaims, error) {
	var claims TokenClaims

	err := paseto.NewV2().Decrypt(token, secretKey, &claims, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to verify token: %w", err)
	}

	if time.Now().After(claims.ExpireAt) {
		return nil, fmt.Errorf("token has expired")
	}

	return &claims, nil
}

func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func Attempt(ctx context.Context, email, password string) (user *models.User, shardID int, err error) {
	// Extract zookeeper from context
	zooKeeper, ok := zookeeper.GetZooKeeper(ctx)
	if !ok {
		err = fmt.Errorf("database connection not available")
		return
	}

	userService := services.NewUserService(zooKeeper)

	// Find user by email using email lookup to get user ID
	userID, _, err := userService.FindUserByEmail(email)
	if err != nil {
		err = fmt.Errorf("invalid credentials")
		return
	}

	shardID, err = zooKeeper.ExtractShardIDFromUserID(userID)
	if err != nil {
		return
	}

	// Get the specific shard for this user
	shard, err := zooKeeper.GetShared(shardID)
	if err != nil {
		err = fmt.Errorf("failed to get user shard: %w", err)
		return
	}

	// Create session on the user's shard
	session, err := shard.NewSession()
	if err != nil {
		err = fmt.Errorf("failed to create database session: %w", err)
		return
	}

	var dbUser models.User
	err = session.Select("id", "name", "email", "password", "timezone", "created_at", "updated_at").
		From("users").
		Where("id = ?", userID).
		LoadOne(&dbUser)
	if err != nil {
		err = fmt.Errorf("invalid credentials")
		return
	}

	user = &dbUser

	// Verify password using bcrypt
	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		err = fmt.Errorf("invalid credentials")
		return
	}

	// Clear password from user struct before returning
	user.Password = ""

	return
}

func verifyToken(ctx context.Context, token string) (*TokenClaims, error) {
	// Get config to extract secret key
	config, ok := utils.GetConfig(ctx)
	if !ok {
		return nil, fmt.Errorf("Can not extract config from context")
	}

	// Verify token and extract claims
	secret := utils.DecodeKey(config.AppKey)
	return VerifyToken(secret, token)
}

func isTokenValid(ctx context.Context, token string, claims *TokenClaims) bool {
	// Extract zookeeper from context
	zooKeeper, ok := zookeeper.GetZooKeeper(ctx)
	if !ok {
		return false
	}

	// Get shard ID from user ID
	shardID, err := zooKeeper.ExtractShardIDFromUserID(claims.UserID)
	if err != nil {
		return false
	}

	// Get the specific shard for this user
	shard, err := zooKeeper.GetShared(shardID)
	if err != nil {
		return false
	}

	// Create session on the user's shard
	session, err := shard.NewSession()
	if err != nil {
		return false
	}

	// Check if token exists in the tokens table and is not expired
	tokenHash := HashToken(token)
	var count int
	err = session.Select("COUNT(*)").
		From("tokens").
		Where("user_id = ? AND token_hash = ? AND expires_at > ?", claims.UserID, tokenHash, time.Now()).
		LoadOne(&count)
	if err != nil {
		return false
	}

	return count > 0
}

// ID get the ID of the authenticated user from token claim after it's been verified and checked against the database
func ID(ctx context.Context, token string) int64 {
	claims, err := verifyToken(ctx, token)
	if err != nil {
		return 0
	}

	if !isTokenValid(ctx, token, claims) {
		return 0
	}

	return claims.UserID
}

// Check if token is valid and has not been revoked
func Check(ctx context.Context, token string) bool {
	claims, err := verifyToken(ctx, token)
	if err != nil {
		return false
	}

	return isTokenValid(ctx, token, claims)
}
