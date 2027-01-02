package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

const minProductionJWTSecretLen = 32

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Auth     AuthConfig
	PDF      PDFConfig
	Docs     DocsConfig
	OTel     OTelConfig
}

type AppConfig struct {
	Name    string `mapstructure:"name"`
	Env     string `mapstructure:"env"`
	Port    string `mapstructure:"port"`
	BaseUrl string `mapstructure:"base_url"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"db_host"`
	Port     int    `mapstructure:"db_port"`
	User     string `mapstructure:"db_user"`
	Password string `mapstructure:"db_password"`
	Name     string `mapstructure:"db_name"`
	SSLMode  string `mapstructure:"db_sslmode"`
	URL      string `mapstructure:"database_url"`
}

func (d DatabaseConfig) DSN() string {
	if trimmed := strings.TrimSpace(d.URL); trimmed != "" {
		return trimmed
	}

	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(d.User, d.Password),
		Host:   fmt.Sprintf("%s:%d", d.Host, d.Port),
		Path:   d.Name,
	}
	if d.SSLMode != "" {
		q := u.Query()
		q.Set("sslmode", d.SSLMode)
		u.RawQuery = q.Encode()
	}
	return u.String()
}

type AuthConfig struct {
	JWTSecret    string `mapstructure:"jwt_secret"`
	AppOrigin    string `mapstructure:"app_origin"`
	CookieSecure bool   `mapstructure:"cookie_secure"`
}

type PDFConfig struct {
	GotenbergURL string `mapstructure:"gotenberg_url"`
}

type DocsConfig struct {
	EnableAPIDocs bool `mapstructure:"enable_api_docs"`
}

type OTelConfig struct {
	ExporterOTLPEndpoint string `mapstructure:"otel_exporter_otlp_endpoint"`
}

func LoadConfig(configPaths ...string) (*Config, error) {
	v := viper.New()

	setDefaultConfig(v)
	bindEnvKeys(v)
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
		return nil, fmt.Errorf("unmarshal app config: %w", err)
	}
	if err := v.Unmarshal(&cfg.Database); err != nil {
		return nil, fmt.Errorf("unmarshal database config: %w", err)
	}
	if err := v.Unmarshal(&cfg.Auth); err != nil {
		return nil, fmt.Errorf("unmarshal auth config: %w", err)
	}
	if err := v.Unmarshal(&cfg.PDF); err != nil {
		return nil, fmt.Errorf("unmarshal pdf config: %w", err)
	}
	if err := v.Unmarshal(&cfg.Docs); err != nil {
		return nil, fmt.Errorf("unmarshal docs config: %w", err)
	}
	if err := v.Unmarshal(&cfg.OTel); err != nil {
		return nil, fmt.Errorf("unmarshal otel config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	if c.Database.Port < 1 || c.Database.Port > 65535 {
		return fmt.Errorf("invalid db_port: %d", c.Database.Port)
	}
	if c.App.Port != "" {
		if port, err := strconv.Atoi(c.App.Port); err != nil || port < 1 || port > 65535 {
			return fmt.Errorf("invalid port: %q", c.App.Port)
		}
	}

	if strings.EqualFold(c.App.Env, "production") {
		secret := strings.TrimSpace(c.Auth.JWTSecret)
		if len(secret) < minProductionJWTSecretLen {
			return fmt.Errorf("jwt_secret must be at least %d characters in production", minProductionJWTSecretLen)
		}
		if strings.HasPrefix(secret, "change-me") || strings.HasPrefix(secret, "dev-") {
			return errors.New("jwt_secret must not use a development placeholder in production")
		}
		if strings.TrimSpace(c.Database.DSN()) == "" {
			return errors.New("database_url or db_* settings are required in production")
		}
	}

	return nil
}

func setDefaultConfig(v *viper.Viper) {
	v.SetDefault("name", "korsa-api")
	v.SetDefault("env", "development")
	v.SetDefault("port", "8080")
	v.SetDefault("base_url", "http://localhost:8080")

	v.SetDefault("db_host", "localhost")
	v.SetDefault("db_port", 5432)
	v.SetDefault("db_user", "korsa_erp")
	v.SetDefault("db_password", "korsa_erp_password")
	v.SetDefault("db_name", "korsa_erp_db")
	v.SetDefault("db_sslmode", "disable")
	v.SetDefault("database_url", "")

	v.SetDefault("jwt_secret", "")
	v.SetDefault("app_origin", "http://localhost:3000")
	v.SetDefault("cookie_secure", false)

	v.SetDefault("gotenberg_url", "http://localhost:3001")
	v.SetDefault("enable_api_docs", true)
	v.SetDefault("otel_exporter_otlp_endpoint", "")
}

func bindEnvKeys(v *viper.Viper) {
	keys := []string{
		"name",
		"env",
		"port",
		"base_url",
		"db_host",
		"db_port",
		"db_user",
		"db_password",
		"db_name",
		"db_sslmode",
		"database_url",
		"jwt_secret",
		"app_origin",
		"cookie_secure",
		"gotenberg_url",
		"enable_api_docs",
		"otel_exporter_otlp_endpoint",
	}
	for _, key := range keys {
		_ = v.BindEnv(key)
	}
}
