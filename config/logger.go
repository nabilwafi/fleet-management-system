package config

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/sirupsen/logrus"
)

// LoggerConfig holds configuration for logging
type LoggerConfig struct {
	Level      string `mapstructure:"level"`
	FilePath   string `mapstructure:"file_path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
	Compress   bool   `mapstructure:"compress"`
}

// LoggerService defines the interface for logging service
type LoggerService interface {
	Setup() error
	GetLogger() *logrus.Logger
}

type loggerService struct {
	config *LoggerConfig
	logger *logrus.Logger
}

func NewLoggerService(config *LoggerConfig) LoggerService {
	return &loggerService{
		config: config,
		logger: logrus.New(),
	}
}

// Setup initializes the logger
func (s *loggerService) Setup() error {
	level, err := logrus.ParseLevel(s.config.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	s.logger.SetLevel(level)

	s.logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:          true,
		DisableLevelTruncation: true,
		DisableColors:          true,
		ForceQuote:             true,
		QuoteEmptyFields:       true,
		DisableSorting:         false,
		SortingFunc:            nil,
		DisableTimestamp:       false,
		TimestampFormat:        "2006-01-02 15:04:05",
		PadLevelText:           true,
	})

	logsDir := filepath.Dir(s.config.FilePath)
	if err := os.MkdirAll(logsDir, 0755); err != nil {
		return fmt.Errorf("failed to create logs directory: %w", err)
	}

	logFile, err := os.OpenFile(
		s.config.FilePath,
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0666,
	)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	s.logger.SetOutput(io.MultiWriter(os.Stdout, logFile))

	s.logger.WithFields(logrus.Fields{
		"level": level.String(),
		"file":  s.config.FilePath,
		"time":  time.Now().Format(time.RFC3339),
	}).Info("Logger initialized")

	return nil
}

func (s *loggerService) GetLogger() *logrus.Logger {
	return s.logger
}
