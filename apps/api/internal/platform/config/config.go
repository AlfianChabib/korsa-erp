package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	App AppConfig
}

type AppConfig struct {
	Name    string `mapstructure:"name"`
	Env     string `mapstructure:"env"`
	Port    string `mapstructure:"port"`
	BaseUrl string `mapstructure:"base_url"`
}

func LoadConfig(configPaths ...string) (*Config, error) {
	v := viper.New()

	setDefaultConfig(v)

	v.AutomaticEnv()

	configFile := ".env"
	if len(configPaths) > 0 && configPaths[0] != "" {
		configFile = configPaths[0]
	}

	v.SetConfigFile(configFile)
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("read config %q: %w", configFile, err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg.App); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &cfg, nil
}

func setDefaultConfig(v *viper.Viper) {
	v.SetDefault("port", "8080")
	v.SetDefault("env", "development")
	v.SetDefault("name", "korsa-api")
	v.SetDefault("base_url", "http://localhost:8080")
}
