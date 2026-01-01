package config

import (
	"fmt"
	"os"
)

type Config struct {
	// Server settings
	Port string

	// Chrome settings
	ChromeURL string

	// AWS settings
	AWSRegion   string
	S3Bucket    string
	S3AccessKey string
	S3SecretKey string
	S3Endpoint  string // Optional: for LocalStack or custom S3 endpoints

	// Tracing settings
	JaegerEndpoint string
}

func LoadConfig() (*Config, error) {
	cfg := &Config{
		Port:           getEnv("PORT", "8080"),
		ChromeURL:      getEnv("CHROME_URL", "http://127.0.0.1:21222"),
		AWSRegion:      getEnv("AWS_REGION", "ap-southeast-1"),
		S3Bucket:       getEnv("S3_BUCKET", "report-engine-storage"),
		S3AccessKey:    getEnv("AWS_S3_ACCESS_KEY", ""),
		S3SecretKey:    getEnv("AWS_S3_KEY_SECRET", ""),
		S3Endpoint:     getEnv("S3_ENDPOINT", ""), // Empty for AWS, set for LocalStack
		JaegerEndpoint: getEnv("JAEGER_ENDPOINT", "http://localhost:14268/api/traces"),
	}

	// Validate required fields
	if cfg.S3AccessKey == "" {
		return nil, fmt.Errorf("AWS_S3_ACCESS_KEY is required")
	}
	if cfg.S3SecretKey == "" {
		return nil, fmt.Errorf("AWS_S3_KEY_SECRET is required")
	}

	return cfg, nil
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}
