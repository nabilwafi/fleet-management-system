package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fleet-management-system/config"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

type LocationData struct {
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

type MockPublisher struct {
	client     mqtt.Client
	vehicles   []string
	baseCoords map[string][2]float64 // vehicle_id -> [lat, lon]
	isRunning  bool
	logger     *logrus.Logger
}

func NewMockPublisher(loggerSvc config.LoggerService) *MockPublisher {
	return &MockPublisher{
		vehicles: []string{
			"B1234XYZ",
			"B5678ABC",
			"B9012DEF",
			"B3456GHI",
			"B7890JKL",
		},
		baseCoords: map[string][2]float64{
			"B1234XYZ": {-6.2088, 106.8456}, // Near geofence center
			"B5678ABC": {-6.2100, 106.8470}, // Slightly away
			"B9012DEF": {-6.2050, 106.8400}, // Different area
			"B3456GHI": {-6.2200, 106.8500}, // Further away
			"B7890JKL": {-6.1950, 106.8350}, // Another area
		},
		isRunning: false,
		logger:    loggerSvc.GetLogger(),
	}
}

func (mp *MockPublisher) Connect() error {

	if err := godotenv.Load(); err != nil {
		mp.logger.Info("No .env file found, using default MQTT settings")
	}

	broker := getEnv("MQTT_BROKER", "tcp://localhost:1883")
	clientID := fmt.Sprintf("mock-publisher-%d", time.Now().Unix())

	opts := mqtt.NewClientOptions()
	opts.AddBroker(broker)
	opts.SetClientID(clientID)
	opts.SetCleanSession(true)
	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(10 * time.Second)

	opts.SetOnConnectHandler(func(client mqtt.Client) {
		mp.logger.WithField("broker", broker).Info("Mock publisher connected to MQTT broker")
	})

	opts.SetConnectionLostHandler(func(client mqtt.Client, err error) {
		mp.logger.WithError(err).Error("Mock publisher connection lost")
	})

	mp.client = mqtt.NewClient(opts)
	token := mp.client.Connect()
	token.Wait()

	if token.Error() != nil {
		return fmt.Errorf("failed to connect to MQTT broker: %w", token.Error())
	}

	return nil
}

func (mp *MockPublisher) StartPublishing() {
	mp.isRunning = true
	mp.logger.Info("Started publishing mock location data every 2 seconds...")

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for mp.isRunning {
		select {
		case <-ticker.C:
			mp.publishLocationData()
		}
	}
}

func (mp *MockPublisher) publishLocationData() {
	for _, vehicleID := range mp.vehicles {

		locationData := mp.generateLocationData(vehicleID)

		jsonData, err := json.Marshal(locationData)
		if err != nil {
			mp.logger.WithFields(logrus.Fields{
				"vehicle_id": vehicleID,
				"error":      err,
			}).Error("Failed to marshal location data for vehicle")
			continue
		}

		topic := fmt.Sprintf("/fleet/vehicle/%s/location", vehicleID)
		token := mp.client.Publish(topic, 1, false, jsonData)
		token.Wait()

		if token.Error() != nil {
			mp.logger.WithFields(logrus.Fields{
				"vehicle_id": vehicleID,
				"error":      token.Error(),
			}).Error("Failed to publish location data for vehicle")
		} else {
			mp.logger.WithFields(logrus.Fields{
				"vehicle_id": vehicleID,
				"latitude":   locationData.Latitude,
				"longitude":  locationData.Longitude,
			}).Info("Published location data for vehicle")
		}
	}
}

func (mp *MockPublisher) generateLocationData(vehicleID string) LocationData {
	baseCoord, exists := mp.baseCoords[vehicleID]
	if !exists {

		baseCoord = [2]float64{-6.2088, 106.8456}
	}

	latOffset := (rand.Float64() - 0.5) * 0.002
	lonOffset := (rand.Float64() - 0.5) * 0.002

	return LocationData{
		VehicleID: vehicleID,
		Latitude:  baseCoord[0] + latOffset,
		Longitude: baseCoord[1] + lonOffset,
		Timestamp: time.Now().Unix(),
	}
}

func (mp *MockPublisher) Stop() {
	mp.isRunning = false
	if mp.client != nil && mp.client.IsConnected() {
		mp.client.Disconnect(250)
		mp.logger.Info("Mock publisher disconnected from MQTT broker")
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {

	loggerSvc := config.NewLoggerService(&config.LoggerConfig{
		Level:      "info",
		FilePath:   "logs/mock_publisher.log",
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
	logger.Info("Starting Fleet Management Mock Publisher...")

	rand.Seed(time.Now().UnixNano())

	publisher := NewMockPublisher(loggerSvc)

	if err := publisher.Connect(); err != nil {
		logger.WithError(err).Fatal("Failed to connect to MQTT broker")
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go publisher.StartPublishing()

	<-sigChan
	logger.Info("Received shutdown signal, stopping mock publisher...")

	publisher.Stop()

	logger.Info("Mock publisher stopped successfully")
}
