package config

import (
	"os"
	"path/filepath"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

type Config struct {
	Database  DatabaseConfig
	MQTT      MQTTConfig
	RabbitMQ  RabbitMQConfig
	Server    ServerConfig
	Geofence  GeofenceConfig
	RateLimit RateLimitConfig
	Logger    LoggerConfig
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type MQTTConfig struct {
	Broker   string
	ClientID string
	Username string
	Password string
}

type RabbitMQConfig struct {
	URL      string
	Exchange string
	Queue    string
}

type ServerConfig struct {
	Port string
	Host string
}

type GeofenceConfig struct {
	Radius    float64
	CenterLat float64
	CenterLon float64
}

type RateLimitConfig struct {
	Max      int
	Duration int
}

func LoadConfig() *Config {
	tempLogger := logrus.New()
	
	if err := godotenv.Load(); err != nil {
		tempLogger.Info("No .env file found, using system environment variables")
	}

	logsDir := filepath.Join("logs")
	if err := os.MkdirAll(logsDir, 0755); err != nil {
		tempLogger.WithError(err).Warn("Failed to create logs directory")
	}

	return &Config{
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "password"),
			Name:     getEnv("DB_NAME", "fleet_management"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		MQTT: MQTTConfig{
			Broker:   getEnv("MQTT_BROKER", "tcp://localhost:1883"),
			ClientID: getEnv("MQTT_CLIENT_ID", "fleet-backend"),
			Username: getEnv("MQTT_USERNAME", ""),
			Password: getEnv("MQTT_PASSWORD", ""),
		},
		RabbitMQ: RabbitMQConfig{
			URL:      getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
			Exchange: getEnv("RABBITMQ_EXCHANGE", "fleet.events"),
			Queue:    getEnv("RABBITMQ_QUEUE", "geofence_alerts"),
		},
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
		},
		Geofence: GeofenceConfig{
			Radius:    getEnvFloat("GEOFENCE_RADIUS", 50.0),
			CenterLat: getEnvFloat("GEOFENCE_CENTER_LAT", -6.2088),
			CenterLon: getEnvFloat("GEOFENCE_CENTER_LON", 106.8456),
		},
		Logger: LoggerConfig{
			Level:      getEnv("LOG_LEVEL", "info"),
			FilePath:   getEnv("LOG_FILE_PATH", filepath.Join("logs", "fleet-management.log")),
			MaxSize:    getEnvInt("LOG_MAX_SIZE", 10),
			MaxBackups: getEnvInt("LOG_MAX_BACKUPS", 5),
			MaxAge:     getEnvInt("LOG_MAX_AGE", 30),
			Compress:   getEnvBool("LOG_COMPRESS", true),
		},
		RateLimit: RateLimitConfig{
			Max:      getEnvInt("RATE_LIMIT_MAX", 100),
			Duration: getEnvInt("RATE_LIMIT_DURATION", 60),
		},
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return fallback
}