package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"fleet-management-system/config"
	"fleet-management-system/dto"

	"github.com/sirupsen/logrus"
)

type GeofenceWorker struct {
	rabbitmqService config.RabbitMQService
	isRunning       bool
	logger          *logrus.Logger
}

func NewGeofenceWorker(rabbitmqService config.RabbitMQService, loggerSvc config.LoggerService) *GeofenceWorker {
	return &GeofenceWorker{
		rabbitmqService: rabbitmqService,
		isRunning:       false,
		logger:          loggerSvc.GetLogger(),
	}
}

func (gw *GeofenceWorker) Start() error {
	gw.logger.Info("Starting Geofence Worker...")

	if err := gw.rabbitmqService.Connect(); err != nil {
		return err
	}

	if err := gw.rabbitmqService.SetupExchangeAndQueue(); err != nil {
		return err
	}

	if err := gw.rabbitmqService.ConsumeGeofenceEvents(gw.handleGeofenceEvent); err != nil {
		return err
	}

	gw.isRunning = true
	gw.logger.Info("Geofence Worker started successfully")
	return nil
}

func (gw *GeofenceWorker) handleGeofenceEvent(message []byte) error {
	gw.logger.WithField("message", string(message)).Info("Processing geofence event")

	var event dto.GeofenceEvent
	if err := json.Unmarshal(message, &event); err != nil {
		gw.logger.WithError(err).Error("Failed to unmarshal geofence event")
		return err
	}

	if err := gw.processEvent(&event); err != nil {
		gw.logger.WithError(err).Error("Failed to process geofence event")
		return err
	}

	gw.logger.WithField("vehicle_id", event.VehicleID).Info("Successfully processed geofence event for vehicle")
	return nil
}

func (gw *GeofenceWorker) processEvent(event *dto.GeofenceEvent) error {

	switch event.Event {
	case "geofence_entry":
		return gw.handleGeofenceEntry(event)
	case "geofence_exit":
		return gw.handleGeofenceExit(event)
	default:
		gw.logger.WithField("event_type", event.Event).Warning("Unknown geofence event type")
	}

	return nil
}

func (gw *GeofenceWorker) handleGeofenceEntry(event *dto.GeofenceEvent) error {
	gw.logger.WithFields(logrus.Fields{
		"vehicle_id": event.VehicleID,
		"latitude":   event.Location.Latitude,
		"longitude":  event.Location.Longitude,
		"timestamp":  event.Timestamp,
		"created_at": event.CreatedAt.Format("2006-01-02 15:04:05 UTC"),
	}).Info("GEOFENCE ENTRY ALERT: Vehicle entered geofence area")
	auditLog := map[string]interface{}{
		"event_type":   "geofence_entry",
		"vehicle_id":   event.VehicleID,
		"location":     event.Location,
		"timestamp":    event.Timestamp,
		"processed_at": event.CreatedAt,
		"action":       "logged_to_audit_trail",
	}

	auditJSON, _ := json.MarshalIndent(auditLog, "", "  ")
	gw.logger.WithField("audit", string(auditJSON)).Info("Audit Log Entry")

	return nil
}

func (gw *GeofenceWorker) handleGeofenceExit(event *dto.GeofenceEvent) error {
	gw.logger.WithFields(logrus.Fields{
		"vehicle_id": event.VehicleID,
		"latitude":   event.Location.Latitude,
		"longitude":  event.Location.Longitude,
		"timestamp":  event.Timestamp,
	}).Info("GEOFENCE EXIT ALERT: Vehicle exited geofence area")
	return nil
}

func (gw *GeofenceWorker) Stop() error {
	if gw.isRunning {
		gw.logger.Info("Stopping Geofence Worker...")
		gw.isRunning = false

		if err := gw.rabbitmqService.Close(); err != nil {
			gw.logger.WithError(err).Error("Error closing RabbitMQ connection")
			return err
		}

		gw.logger.Info("Geofence Worker stopped successfully")
	}
	return nil
}

func main() {

	loggerSvc := config.NewLoggerService(&config.LoggerConfig{
		Level:      "info",
		FilePath:   "logs/geofence_worker.log",
		MaxSize:    10,
		MaxBackups: 5,
		MaxAge:     30,
		Compress:   true,
	})
	if err := loggerSvc.Setup(); err != nil {
		fmt.Printf("Failed to setup logger: %v\n", err)
		os.Exit(1)
	}
	logger := loggerSvc.GetLogger()
	logger.Info("Starting Fleet Management Geofence Worker...")

	conf := config.LoadConfig()

	rabbitmqService := config.NewRabbitMQService(conf.RabbitMQ, loggerSvc)

	worker := NewGeofenceWorker(rabbitmqService, loggerSvc)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	if err := worker.Start(); err != nil {
		logger.WithError(err).Fatal("Failed to start geofence worker")
	}

	logger.Info("Geofence Worker is running. Press Ctrl+C to stop...")
	<-sigChan
	logger.Info("Received shutdown signal, stopping geofence worker...")

	if err := worker.Stop(); err != nil {
		logger.WithError(err).Error("Error stopping geofence worker")
	}

	logger.Info("Geofence Worker stopped successfully")
}
