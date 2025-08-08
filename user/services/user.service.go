package services

import (
	"fmt"
	"time"

	"mohammedmanssour.me/tinyurl/zookeeper"
)

type UserService struct {
	zooKeeper *zookeeper.ZooKeeper
}

func NewUserService(zk *zookeeper.ZooKeeper) *UserService {
	return &UserService{
		zooKeeper: zk,
	}
}

// IsEmailTaken checks if an email exists in the email_lookup table on the first physical shard
func (service *UserService) IsEmailTaken(email string) (bool, error) {
	// Get the first physical shard for email_lookup table (public schema)
	firstShard, err := service.zooKeeper.GetFirstPhysicalShard()
	if err != nil {
		return false, fmt.Errorf("failed to get first physical shard: %w", err)
	}

	// Create session (automatically uses the shard's schema which is public)
	session, err := firstShard.NewSession()
	if err != nil {
		return false, fmt.Errorf("failed to create database session: %w", err)
	}

	// Check if email exists in email_lookup table
	var count int
	err = session.Select("COUNT(*)").
		From("email_lookup").
		Where("email = ?", email).
		LoadOne(&count)
	if err != nil {
		return false, fmt.Errorf("database error while checking email: %w", err)
	}

	return count > 0, nil
}

// RegisterEmailLookup adds the email to the email_lookup table on the first physical shard
func (service *UserService) RegisterEmailLookup(email string, userID int64, shardID int) error {
	// Get the first physical shard for email_lookup table (public schema)
	firstShard, err := service.zooKeeper.GetFirstPhysicalShard()
	if err != nil {
		return fmt.Errorf("failed to get first physical shard: %w", err)
	}

	// Create session (automatically uses the shard's schema which is public)
	session, err := firstShard.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create database session: %w", err)
	}

	// Insert into email_lookup table
	_, err = session.InsertInto("email_lookup").
		Columns("email", "user_id", "shard_id", "created_at").
		Values(email, userID, shardID, time.Now()).
		Exec()
	if err != nil {
		return fmt.Errorf("failed to insert into email_lookup: %w", err)
	}

	return nil
}
