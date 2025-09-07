package configs

import (
	"log"
	"os"
	"strconv"
	"time"
	"github.com/joho/godotenv"
)

type Config struct {
	ServerHost          string
	ServerPort          string
	DatabaseHost        string
	DatabasePort        string
	DatabaseUser        string
	DatabasePassword    string
	DatabaseName        string
	DBConnectionString  string
	JWTSecretKey        string
	JWTExpiryTime       time.Duration
}

var ENVS, _ = LoadConfig()

func LoadConfig() (*Config, error) {
	err := godotenv.Load(".env")

	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	cfg := &Config{
		ServerHost:          getEnv("SERVER_HOST", "localhost"),
		ServerPort:          getEnv("SERVER_PORT", "8080"),
		DatabaseHost:        getEnv("DATABASE_HOST", "postgres"),
		DatabasePort:        getEnv("DATABASE_PORT", "5432"),
		DatabaseUser:        getEnv("DATABASE_USER", "postgres"),
		DatabasePassword:    getEnv("DATABASE_PASSWORD", "12345678"),
		DatabaseName:        getEnv("DATABASE_NAME", "chapa"),
		DBConnectionString:  getEnv("DATABASE_URL", ""),
		JWTSecretKey:        getEnv("JWT_SECRET_KEY", "very_secure"),
		JWTExpiryTime:       time.Duration(getTimeEnv("JWT_EXPIRY_TIME", 3600)) * time.Second,
	}

	return cfg, nil
}

func getEnv(key string, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}

	return defaultValue
}

func getTimeEnv(key string, defaultValue int64) int64 {
	if value, ok := os.LookupEnv(key); ok {
		i, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return defaultValue
		}
		return i
	}
	return defaultValue
}
