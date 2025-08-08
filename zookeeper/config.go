package zookeeper

import (
	"errors"

	_ "github.com/lib/pq"
	"github.com/spf13/viper"
)

var ErrLogicalShard = errors.New("Can not connect to logical shards")

type config struct {
	Shards []dbShard `mapstructure:"shards"`
}

func loadConfig(path string) (map[int]*dbShard, error) {
	shards := make(map[int]*dbShard)
	viper.SetConfigFile(path)
	if err := viper.ReadInConfig(); err != nil {
		return shards, err
	}

	var c config
	if err := viper.Unmarshal(&c); err != nil {
		return shards, err
	}

	for _, shard := range c.Shards {
		shards[shard.ID] = &shard
	}

	return shards, nil
}
