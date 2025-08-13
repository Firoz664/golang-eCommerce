package config

import (
	"fmt"
	"log"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server        ServerConfig
	Database      DatabaseConfig
	Redis         RedisConfig
	JWT           JWTConfig
	Email         EmailConfig
	Security      SecurityConfig
	Logging       LoggingConfig
	Tracing       TracingConfig
	Elasticsearch *ElasticsearchConfig
}

type ServerConfig struct {
	Port string
	Host string
	Env  string
}

type DatabaseConfig struct {
	URI    string
	DBName string
}

type RedisConfig struct {
	URL      string
	Password string
	DB       int
}

type JWTConfig struct {
	Secret        string
	RefreshSecret string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
}

type EmailConfig struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	FromEmail    string
}

type SecurityConfig struct {
	BCryptCost           int
	RateLimitRequests    int
	RateLimitWindow      time.Duration
}

type LoggingConfig struct {
	Level  string
	Format string
}

type TracingConfig struct {
	ServiceName     string
	JaegerEndpoint  string
}

type ElasticsearchConfig struct {
	URLs      []string `mapstructure:"urls"`
	Username  string   `mapstructure:"username"`
	Password  string   `mapstructure:"password"`
	CloudID   string   `mapstructure:"cloud_id"`
	APIKey    string   `mapstructure:"api_key"`
	VerifySSL bool     `mapstructure:"verify_ssl"`
	Timeout   int      `mapstructure:"timeout"`
}

func Load() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Warning: Could not read config file: %v", err)
	}

	setDefaults()

	var cfg Config

	cfg.Server = ServerConfig{
		Port: viper.GetString("PORT"),
		Host: viper.GetString("HOST"),
		Env:  viper.GetString("ENV"),
	}

	cfg.Database = DatabaseConfig{
		URI:    viper.GetString("MONGO_URI"),
		DBName: viper.GetString("MONGO_DB_NAME"),
	}

	cfg.Redis = RedisConfig{
		URL:      viper.GetString("REDIS_URL"),
		Password: viper.GetString("REDIS_PASSWORD"),
		DB:       viper.GetInt("REDIS_DB"),
	}

	accessExpiry, err := time.ParseDuration(viper.GetString("JWT_ACCESS_EXPIRY"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_ACCESS_EXPIRY: %w", err)
	}

	refreshExpiry, err := time.ParseDuration(viper.GetString("JWT_REFRESH_EXPIRY"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_REFRESH_EXPIRY: %w", err)
	}

	cfg.JWT = JWTConfig{
		Secret:        viper.GetString("JWT_SECRET"),
		RefreshSecret: viper.GetString("JWT_REFRESH_SECRET"),
		AccessExpiry:  accessExpiry,
		RefreshExpiry: refreshExpiry,
	}

	cfg.Email = EmailConfig{
		SMTPHost:     viper.GetString("SMTP_HOST"),
		SMTPPort:     viper.GetInt("SMTP_PORT"),
		SMTPUsername: viper.GetString("SMTP_USERNAME"),
		SMTPPassword: viper.GetString("SMTP_PASSWORD"),
		FromEmail:    viper.GetString("FROM_EMAIL"),
	}

	rateLimitWindow, err := time.ParseDuration(viper.GetString("RATE_LIMIT_WINDOW"))
	if err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_WINDOW: %w", err)
	}

	cfg.Security = SecurityConfig{
		BCryptCost:        viper.GetInt("BCRYPT_COST"),
		RateLimitRequests: viper.GetInt("RATE_LIMIT_REQUESTS"),
		RateLimitWindow:   rateLimitWindow,
	}

	cfg.Logging = LoggingConfig{
		Level:  viper.GetString("LOG_LEVEL"),
		Format: viper.GetString("LOG_FORMAT"),
	}

	cfg.Tracing = TracingConfig{
		ServiceName:    viper.GetString("OTEL_SERVICE_NAME"),
		JaegerEndpoint: viper.GetString("OTEL_JAEGER_ENDPOINT"),
	}

	// Elasticsearch config (optional)
	if viper.GetString("ELASTICSEARCH_URL") != "" {
		cfg.Elasticsearch = &ElasticsearchConfig{
			URLs:      []string{viper.GetString("ELASTICSEARCH_URL")},
			Username:  viper.GetString("ELASTICSEARCH_USERNAME"),
			Password:  viper.GetString("ELASTICSEARCH_PASSWORD"),
			CloudID:   viper.GetString("ELASTICSEARCH_CLOUD_ID"),
			APIKey:    viper.GetString("ELASTICSEARCH_API_KEY"),
			VerifySSL: viper.GetBool("ELASTICSEARCH_VERIFY_SSL"),
			Timeout:   viper.GetInt("ELASTICSEARCH_TIMEOUT"),
		}
	}

	if err := validateConfig(&cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

func setDefaults() {
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("HOST", "0.0.0.0")
	viper.SetDefault("ENV", "development")
	viper.SetDefault("MONGO_URI", "mongodb://localhost:27017/ecomm")
	viper.SetDefault("MONGO_DB_NAME", "ecomm")
	viper.SetDefault("REDIS_URL", "redis://localhost:6379")
	viper.SetDefault("REDIS_DB", 0)
	viper.SetDefault("JWT_ACCESS_EXPIRY", "15m")
	viper.SetDefault("JWT_REFRESH_EXPIRY", "7d")
	viper.SetDefault("BCRYPT_COST", 12)
	viper.SetDefault("RATE_LIMIT_REQUESTS", 100)
	viper.SetDefault("RATE_LIMIT_WINDOW", "15m")
	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("LOG_FORMAT", "json")
	viper.SetDefault("OTEL_SERVICE_NAME", "golang-ecomm")
	viper.SetDefault("ELASTICSEARCH_VERIFY_SSL", false)
	viper.SetDefault("ELASTICSEARCH_TIMEOUT", 10)
}

func validateConfig(cfg *Config) error {
	if cfg.JWT.Secret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}
	if cfg.JWT.RefreshSecret == "" {
		return fmt.Errorf("JWT_REFRESH_SECRET is required")
	}
	if cfg.Database.URI == "" {
		return fmt.Errorf("MONGO_URI is required")
	}
	if cfg.Database.DBName == "" {
		return fmt.Errorf("MONGO_DB_NAME is required")
	}
	if cfg.Security.BCryptCost < 10 || cfg.Security.BCryptCost > 15 {
		return fmt.Errorf("BCRYPT_COST must be between 10 and 15")
	}
	return nil
}