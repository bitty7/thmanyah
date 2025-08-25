package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	YouTube  YouTubeConfig
	Cache    CacheConfig
}

type ServerConfig struct {
	Port        int    `env:"SERVER_PORT" envDefault:"8080"`
	Host        string `env:"SERVER_HOST" envDefault:"localhost"`
	BaseURL     string `env:"SERVER_BASE_URL" envDefault:"http://localhost:8080"`
	Environment string `env:"ENVIRONMENT" envDefault:"development"`
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

type RedisConfig struct {
	Address  string
	Password string
	DB       int
}

type YouTubeConfig struct {
	APIKey     string
	ChannelID  string
	MaxResults int
}

type CacheConfig struct {
	TTL time.Duration
}

func Load() (*Config, error) {
	isKubernetes := false
	if _, err := os.Stat("/var/run/secrets/kubernetes.io/serviceaccount"); err == nil {
		isKubernetes = true
	}

	if !isKubernetes {
		if err := godotenv.Load(); err != nil {
			// .env file is optional
		}
	}

	cfg := &Config{}

	cfg.Server.Host = getEnv("SERVER_HOST", "localhost")
	cfg.Server.Port = getEnvAsInt("SERVER_PORT", 8080)
	cfg.Server.BaseURL = getEnv("SERVER_BASE_URL", "http://localhost:8080")
	cfg.Server.Environment = getEnv("ENVIRONMENT", "development")

	cfg.Database.Host = getEnv("DB_HOST", "localhost")
	cfg.Database.Port = getEnvAsInt("DB_PORT", 5432)
	cfg.Database.User = getEnv("DB_USER", "postgres")
	cfg.Database.Password = getEnv("DB_PASSWORD", "postgres")
	cfg.Database.Name = getEnv("DB_NAME", "thmanyah")
	cfg.Database.SSLMode = getEnv("DB_SSLMODE", "disable")

	redisHost := getEnv("REDIS_HOST", "localhost")
	redisPort := getEnvAsInt("REDIS_PORT", 6379)
	cfg.Redis.Address = fmt.Sprintf("%s:%d", redisHost, redisPort)
	cfg.Redis.Password = getEnv("REDIS_PASSWORD", "")
	cfg.Redis.DB = getEnvAsInt("REDIS_DB", 0)

	cfg.YouTube.APIKey = getEnv("YOUTUBE_API_KEY", "")
	cfg.YouTube.ChannelID = getEnv("YOUTUBE_CHANNEL_ID", "")
	cfg.YouTube.MaxResults = getEnvAsInt("YOUTUBE_MAX_RESULTS", 50)

	cacheTTL := getEnvAsInt("CACHE_TTL_SECONDS", 300)
	cfg.Cache.TTL = time.Duration(cacheTTL) * time.Second

	return cfg, nil
}

func (c *Config) validate() error {
	if c.YouTube.APIKey == "" {
		return fmt.Errorf("YOUTUBE_API_KEY is required")
	}
	return nil
}

func (c *Config) GetDatabaseDSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=UTC",
		c.Database.Host,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
		c.Database.Port,
		c.Database.SSLMode,
	)
}

func (c *Config) GetRedisAddr() string {
	return c.Redis.Address
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
