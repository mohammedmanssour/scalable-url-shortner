package utils

import (
	"context"

	"github.com/spf13/viper"
)

// ✅ Private key type - no external collisions possible
type contextKey string

const configKey contextKey = "config"

type Config struct {
	AppEnv           string `mapstructure:"APP_ENV"`
	AppUrl           string `mapstructure:"APP_URL"`
	AppKey           string `mapstructure:"APP_KEY"`
	Port             uint16 `mapstructure:"APP_PORT"`
	TokenDuration    int64  `mapstructure:"TOKEN_DURATION_IN_MINUTES"`
	ShardsConfigPath string `mapstructure:"DATABASE_CONFIG_FILE"`
	
	// Redis configuration
	RedisAddr        string `mapstructure:"REDIS_ADDR"`
	RedisPassword    string `mapstructure:"REDIS_PASSWORD"`
	RedisDB          int    `mapstructure:"REDIS_DB"`
	RedisEnabled     bool   `mapstructure:"REDIS_ENABLED"`
	RedisCacheTTL    int64  `mapstructure:"REDIS_CACHE_TTL_MINUTES"`
}

func LoadConfig(path string) (config Config, err error) {
	viper.SetConfigFile(".env")

	if err = viper.ReadInConfig(); err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	return
}

func WithConfig(ctx context.Context, config Config) context.Context {
	return context.WithValue(ctx, configKey, config)
}

// GetConfig Helper function to get config from context
func GetConfig(ctx context.Context) (Config, bool) {
	config, ok := ctx.Value(configKey).(Config)
	return config, ok
}
