package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"fleet-management-system/repository"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DatabaseService interface {
	Connect() (*gorm.DB, error)
	Migrate(db *gorm.DB) error
	Close(db *gorm.DB) error
	HealthCheck(db *gorm.DB) error
}

type databaseService struct {
	config DatabaseConfig
	logger *logrus.Logger
}

func NewDatabaseService(conf DatabaseConfig, loggerSvc LoggerService) DatabaseService {
	return &databaseService{
		config: conf,
		logger: loggerSvc.GetLogger(),
	}
}

func (s *databaseService) Connect() (*gorm.DB, error) {

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
		s.config.Host,
		s.config.User,
		s.config.Password,
		s.config.Name,
		s.config.Port,
		s.config.SSLMode,
	)

	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Info,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"host":     s.config.Host,
		"port":     s.config.Port,
		"database": s.config.Name,
	}).Info("Successfully connected to PostgreSQL database")
	return db, nil
}

func (s *databaseService) Migrate(db *gorm.DB) error {
	s.logger.Info("Running database migrations...")

	if err := repository.AutoMigrate(db); err != nil {
		return fmt.Errorf("failed to run database migrations: %w", err)
	}

	s.logger.Info("Database migrations completed successfully")
	return nil
}

func (s *databaseService) Close(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("failed to close database connection: %w", err)
	}

	s.logger.Info("Database connection closed")
	return nil
}

func (s *databaseService) HealthCheck(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("database connection is nil")
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}

	return nil
}
