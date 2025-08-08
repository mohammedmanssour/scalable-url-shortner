package zookeeper

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type contextKey string

const zookeeperKey contextKey = "config"

type ZooKeeper struct {
	mu     sync.RWMutex
	shards map[int]*dbShard
}

func NewZooKeeper(shardsConfigPath string) (*ZooKeeper, error) {
	var err error
	zooKeeper := &ZooKeeper{}
	zooKeeper.shards, err = loadConfig(shardsConfigPath)

	if err != nil {
		return nil, err
	}

	return zooKeeper, nil
}

func (self *ZooKeeper) Start() error {
	for _, shard := range self.shards {
		err := shard.Connect()

		if err == nil {
			continue
		}

		if err == ErrLogicalShard {
			referencedDBShard, err := self.GetShared(shard.Ref)
			if err != nil {
				return fmt.Errorf("Could not found ref shard, error: %s", err)
			}

			shard.Conn = referencedDBShard.Conn
			continue
		}

		return fmt.Errorf("Error connecting to shared %d, error: %s", shard.ID, err)
	}

	return self.Migrate()
}

func (self *ZooKeeper) GetShared(shardId int) (*dbShard, error) {
	shard, ok := self.shards[shardId]
	if !ok {
		return nil, fmt.Errorf("Shard %d not found", shardId)
	}

	return shard, nil
}

func (self *ZooKeeper) Select() (*dbShard, error) {
	self.mu.RLock()
	defer self.mu.RUnlock()

	if len(self.shards) == 0 {
		return nil, fmt.Errorf("no shards available")
	}

	var availableShards []*dbShard
	for _, shard := range self.shards {
		if shard.Conn != nil {
			availableShards = append(availableShards, shard)
		}
	}

	if len(availableShards) == 0 {
		return nil, fmt.Errorf("no connected shards available")
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	selectedShard := availableShards[r.Intn(len(availableShards))]

	return selectedShard, nil
}

func (self *ZooKeeper) GetFirstPhysicalShard() (*dbShard, error) {
	self.mu.RLock()
	defer self.mu.RUnlock()

	for _, shard := range self.shards {
		if !shard.IsLogicalShard() && shard.Conn != nil && shard.Schema == "public" {
			return shard, nil
		}
	}

	return nil, fmt.Errorf("first physical shard not available")
}

func (self *ZooKeeper) Migrate() error {
	self.mu.RLock()
	defer self.mu.RUnlock()

	for _, shard := range self.shards {
		if err := shard.Migrate("./migrations"); err != nil {
			return fmt.Errorf("failed to migrate shard %d: %w", shard.ID, err)
		}
	}

	return nil
}

func (self *ZooKeeper) Close() {
	self.mu.RLock()
	defer self.mu.RLocker().Unlock()
	for _, shard := range self.shards {
		_ = shard.Conn.Close()
	}
}

func WithZooKeeper(ctx context.Context, zooKeeper *ZooKeeper) context.Context {
	return context.WithValue(ctx, zookeeperKey, zooKeeper)
}

// GetZooKeeper Helper function to get zoo keeper from context
func GetZooKeeper(ctx context.Context) (*ZooKeeper, bool) {
	zooKeeper, ok := ctx.Value(zookeeperKey).(*ZooKeeper)
	return zooKeeper, ok
}

// ExtractShardIDFromUserID extracts the shard ID from Instagram-style UUID
func (self *ZooKeeper) ExtractShardIDFromUserID(userID int64) (int, error) {
	if userID <= 0 {
		return 0, errors.New("invalid user ID: must be positive")
	}

	// Shift right by 10 bits to remove sequence bits
	// Then mask with 0x1FFF (13 bits: 2^13 - 1 = 8191)
	shardID := (userID >> 10) & 0x1FFF

	// Validate shard ID range (1-8191 for Instagram-style)
	if shardID < 1 || shardID > 8191 {
		return 0, fmt.Errorf("invalid shard ID: %d (must be 1-8191)", shardID)
	}

	return int(shardID), nil
}
