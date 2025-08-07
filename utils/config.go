package utils

import "github.com/spf13/viper"

type Config struct {
	AppEnv string `mapstructure:"APP_ENV"`
	Port   uint16 `mapstructure:"APP_PORT"`
}

func LoadConfig(path string) (config Config, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigFile(".env")

	if err = viper.ReadInConfig(); err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	return
}
