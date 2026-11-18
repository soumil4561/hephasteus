package config

import (
	"log"
	"os"
	"strconv"
	"strings"
)

type WorkerConfig struct {
	QueueBackend   string
	PubSubProject  string
	ImageTaskTopic string
}

func LoadWorkerConfig() *WorkerConfig {
	cfg := &WorkerConfig{
		QueueBackend:   os.Getenv("QUEUE_BACKEND"),
		PubSubProject:  os.Getenv("PUBSUB_PROJECT"),
		ImageTaskTopic: os.Getenv("PUBSUB_TOPIC"),
	}

	if cfg.QueueBackend == "" {
		log.Fatal("QUEUE_BACKEND is required")
	}

	return cfg
}

type Config struct {
	AppEnv                             string
	Port                               string
	LogLevel                           string
	CorsAllowedOrigins                 []string
	ImageUploadSizeLimitMB             uint
	ProcessedImageCacheExpiryInSeconds uint
	RateLimitRequestsPerSecond         uint

	DB struct {
		Host                 string
		Port                 string
		User                 string
		Password             string
		Name                 string
		SSLMode              string
		MaxOpenConns         uint
		MaxIdleConns         uint
		ConnMaxLifetimeInSec uint
		ConnMaxIdleTimeInSec uint
	}

	JWT struct {
		AccessSecret          string
		RefreshSecret         string
		AuthIssuer            string
		AccessExpiryInMinutes uint
		RefreshExpiryInDays   uint
	}

	S3 S3Config
}

func Load() *Config {
	cfg := &Config{}

	cfg.AppEnv = getEnv("APP_ENV", "development")
	cfg.Port = getEnv("PORT", "8080")
	cfg.LogLevel = getEnv("LOG_LEVEL", "info")

	cfg.DB.Host = mustGet("DB_HOST")
	cfg.DB.Port = mustGet("DB_PORT")
	cfg.DB.User = mustGet("DB_USER")
	cfg.DB.Password = mustGet("DB_PASSWORD")
	cfg.DB.Name = mustGet("DB_NAME")
	cfg.DB.SSLMode = getEnv("DB_SSL_MODE", "disable")
	cfg.DB.MaxOpenConns = getEnvAsUint("DB_MAX_OPEN_CONNS", 100)
	cfg.DB.MaxIdleConns = getEnvAsUint("DB_MAX_IDLE_CONNS", 10)
	cfg.DB.ConnMaxLifetimeInSec = getEnvAsUint("DB_CONN_MAX_LIFETIME_IN_SECONDS", 3600)
	cfg.DB.ConnMaxIdleTimeInSec = getEnvAsUint("DB_CONN_MAX_IDLE_TIME_IN_SECONDS", 1800)

	cfg.JWT.AccessSecret = getEnv("JWT_ACCESS_SECRET", "secret1")
	cfg.JWT.RefreshSecret = getEnv("JWT_REFRESH_SECRET", "secret2")
	cfg.JWT.AuthIssuer = getEnv("AUTH_ISSUER", "hephaestus")
	cfg.JWT.RefreshExpiryInDays = getEnvAsUint("JWT_REFRESH_EXPIRY_IN_DAYS", 7)
	cfg.JWT.AccessExpiryInMinutes = getEnvAsUint("JWT_ACCESS_EXPIRY_IN_MINUTES", 30)

	cfg.S3.AccessKeyId = mustGet("S3_ACCESS_KEY")
	cfg.S3.SecretAccessKey = mustGet("S3_SECRET_KEY")
	cfg.S3.Endpoint = mustGet("S3_ENDPOINT")
	cfg.S3.Region = getEnv("S3_REGION", "us-east-1")
	cfg.S3.UploadBucket = getEnv("S3_UPLOAD_BUCKET", "uploads")
	cfg.S3.ProcessedBucket = getEnv("S3_PROCESSED_BUCKET", "processed")
	cfg.S3.UploadUrlExpiryTimeInSeconds = getEnvAsUint("S3_UPLOAD_URL_EXPIRY_TIME_IN_SECONDS", 60*15)

	originsStr := getEnv("CORS_ALLOWED_ORIGINS", "")
	if originsStr != "" {
		cfg.CorsAllowedOrigins = strings.Split(originsStr, ",")
	}

	cfg.ImageUploadSizeLimitMB = getEnvAsUint("IMAGE_UPLOAD_SIZE_LIMIT_MB", 10)

	cfg.ProcessedImageCacheExpiryInSeconds = getEnvAsUint("PROCESSED_IMAGE_CACHE_EXPIRY_IN_SECONDS", 60*60*24)

	cfg.RateLimitRequestsPerSecond = getEnvAsUint("RATE_LIMIT_REQUESTS_PER_SECOND", 10)

	return cfg
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func mustGet(key string) string {
	v, ok := os.LookupEnv(key)
	if !ok {
		log.Fatalf("missing required env var: %s", key)
	}
	return v
}

func getEnvAsInt(key string, fallback uint) uint {
	if v, ok := os.LookupEnv(key); ok {
		val, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			return fallback
		}
		return uint(val)
	}
	return fallback
}

func getEnvAsUint(key string, fallback uint) uint {
	if v, ok := os.LookupEnv(key); ok {
		val, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			return fallback
		}
		return uint(val)
	}
	return fallback
}

func getEnvAsBool(key string, fallback bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		val, err := strconv.ParseBool(v)
		if err != nil {
			return fallback
		}
		return val
	}
	return fallback
}
