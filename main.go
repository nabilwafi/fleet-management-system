package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"fleet-management-system/config"
	"fleet-management-system/controller"
	"fleet-management-system/controller/mqtt"
	"fleet-management-system/helpers"
	"fleet-management-system/repository"
	"fleet-management-system/route"
	"fleet-management-system/service"

	"github.com/sirupsen/logrus"
)

type Application struct {
	config                  *config.Config
	loggerService           config.LoggerService
	databaseService         config.DatabaseService
	mqttService             config.MQTTService
	rabbitmqService         config.RabbitMQService
	locationService         service.VehicleLocationService
	mqttSubscriptionHandler *mqtt.MQTTSubscriptionHandler
	router                  *route.Router
	logger                  *logrus.Logger
}

func NewApplication() *Application {
	return &Application{}
}

func (app *Application) Initialize() error {

	fmt.Println("Initializing Fleet Management System...")

	app.config = config.LoadConfig()
	fmt.Println("Configuration loaded")

	app.loggerService = config.NewLoggerService(&app.config.Logger)
	if err := app.loggerService.Setup(); err != nil {
		return fmt.Errorf("failed to setup logger: %w", err)
	}
	app.logger = app.loggerService.GetLogger()
	app.logger.Info("Logger initialized")

	helpers.InitValidator()
	app.logger.Info("Validator initialized")

	app.databaseService = config.NewDatabaseService(app.config.Database, app.loggerService)
	db, err := app.databaseService.Connect()
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	app.logger.Info("Database connected")

	if err := app.databaseService.Migrate(db); err != nil {
		return fmt.Errorf("failed to run database migrations: %w", err)
	}
	app.logger.Info("Database migrations completed")

	locationRepo := repository.NewVehicleLocationRepository(db)
	app.logger.Info("Repository initialized")

	app.rabbitmqService = config.NewRabbitMQService(app.config.RabbitMQ, app.loggerService)
	if err := app.rabbitmqService.Connect(); err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}
	if err := app.rabbitmqService.SetupExchangeAndQueue(); err != nil {
		return fmt.Errorf("failed to setup RabbitMQ exchange and queue: %w", err)
	}
	app.logger.Info("RabbitMQ connected and configured")

	app.locationService = service.NewVehicleLocationService(
		locationRepo,
		app.rabbitmqService,
		app.config.Geofence,
		app.loggerService,
	)
	app.logger.Info("Location service initialized")

	app.mqttSubscriptionHandler = mqtt.NewMQTTSubscriptionHandler(app.locationService, app.loggerService)
	app.logger.Info("MQTT subscription handler initialized")

	app.mqttService = config.NewMQTTService(app.config.MQTT, app.loggerService)
	if err := app.mqttService.Connect(); err != nil {
		return fmt.Errorf("failed to connect to MQTT broker: %w", err)
	}
	app.logger.Info("MQTT connected")

	if err := app.mqttSubscriptionHandler.SubscribeToLocationUpdates(app.mqttService); err != nil {
		return fmt.Errorf("failed to subscribe to MQTT location updates: %w", err)
	}
	app.logger.Info("MQTT subscriptions configured")

	responseHelper := helpers.NewResponseHelper(app.loggerService)
	app.logger.Info("Response helper initialized")

	vehicleHandler := controller.NewVehicleLocationController(app.locationService, responseHelper)
	app.logger.Info("Handlers initialized")

	app.router = route.NewRouter(vehicleHandler, app.config.RateLimit, app.logger, responseHelper)
	app.router.Setup()
	app.logger.Info("Router configured")

	app.logger.Info("Fleet Management System initialized successfully")
	return nil
}

func (app *Application) Start() error {
	address := fmt.Sprintf("%s:%s", app.config.Server.Host, app.config.Server.Port)
	app.logger.WithField("address", address).Info("Starting HTTP server")

	go func() {
		if err := app.router.Start(address); err != nil {
			app.logger.WithError(err).Error("Server error")
		}
	}()

	app.logger.WithField("url", fmt.Sprintf("http://%s", address)).Info("Fleet Management API is running")
	app.logger.Info("Available endpoints:")

	return nil
}

func (app *Application) Stop() error {
	app.logger.Info("Shutting down Fleet Management System...")

	if app.router != nil {
		if err := app.router.Shutdown(); err != nil {
			app.logger.WithError(err).Error("Error shutting down HTTP server")
		}
	}

	if app.mqttService != nil {
		app.mqttService.Disconnect()
		app.logger.Info("MQTT disconnected")
	}

	if app.rabbitmqService != nil {
		if err := app.rabbitmqService.Close(); err != nil {
			app.logger.WithError(err).Error("Error closing RabbitMQ")
		} else {
			app.logger.Info("RabbitMQ disconnected")
		}
	}

	if app.databaseService != nil {
		app.logger.Info("Database connection closed")
	}

	app.logger.Info("Fleet Management System stopped gracefully")
	return nil
}

func main() {

	fmt.Println("Starting Fleet Management System...")

	app := NewApplication()

	if err := app.Initialize(); err != nil {
		fmt.Printf("Failed to initialize application: %v\n", err)
		os.Exit(1)
	}

	if err := app.Start(); err != nil {
		app.logger.WithError(err).Fatal("Failed to start application")
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	app.logger.Info("Received shutdown signal")

	if err := app.Stop(); err != nil {
		app.logger.WithError(err).Error("Error during shutdown")
		os.Exit(1)
	}

	app.logger.Info("Goodbye!")
}
