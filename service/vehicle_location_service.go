package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"fleet-management-system/config"
	"fleet-management-system/dto"
	"fleet-management-system/helpers"
	"fleet-management-system/model"
	"fleet-management-system/repository"
	"fleet-management-system/utils"

	"github.com/sirupsen/logrus"
)

type VehicleLocationService interface {
	ProcessLocationData(locationReq *dto.LocationRequest) error
	GetLatestLocation(vehicleID string) (*dto.LocationResponse, error)
	GetLocationHistory(req *dto.LocationHistoryRequest) (*dto.LocationHistoryResponse, error)
	CheckGeofenceAndPublish(location *model.VehicleLocation) error
	HandleLocationMessage(payload []byte, topic string) error
}

type vehicleLocationService struct {
	repo         repository.VehicleLocationRepository
	rabbitmqSvc  config.RabbitMQService
	geofenceConf config.GeofenceConfig
	logger       *logrus.Logger
}

func NewVehicleLocationService(
	repo repository.VehicleLocationRepository,
	rabbitmqSvc config.RabbitMQService,
	geofenceConf config.GeofenceConfig,
	loggerSvc config.LoggerService,
) VehicleLocationService {
	return &vehicleLocationService{
		repo:         repo,
		rabbitmqSvc:  rabbitmqSvc,
		geofenceConf: geofenceConf,
		logger:       loggerSvc.GetLogger(),
	}
}

func (s *vehicleLocationService) ProcessLocationData(locationReq *dto.LocationRequest) error {

	if err := helpers.ValidateLocationRequest(locationReq); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	location := &model.VehicleLocation{
		VehicleID: locationReq.VehicleID,
		Latitude:  locationReq.Latitude,
		Longitude: locationReq.Longitude,
		Timestamp: locationReq.Timestamp,
	}

	if err := s.repo.Create(location); err != nil {
		return fmt.Errorf("failed to save location: %w", err)
	}

	if err := s.CheckGeofenceAndPublish(location); err != nil {
		s.logger.WithFields(logrus.Fields{
			"vehicle_id": location.VehicleID,
			"error":      err,
		}).Warning("Failed to check geofence for vehicle")

	}

	s.logger.WithFields(logrus.Fields{
		"vehicle_id": location.VehicleID,
	}).Info("Successfully processed location data for vehicle")
	return nil
}

func (s *vehicleLocationService) HandleLocationMessage(payload []byte, topic string) error {
	s.logger.WithFields(logrus.Fields{
		"topic": topic,
	}).Info("Received message on topic")

	var locationReq dto.LocationRequest
	if err := json.Unmarshal(payload, &locationReq); err != nil {
		return fmt.Errorf("failed to unmarshal location data: %w", err)
	}

	if locationReq.VehicleID == "" {
		vehicleID := s.extractVehicleIDFromTopic(topic)
		if vehicleID == "" {
			return fmt.Errorf("failed to extract vehicle ID from topic: %s", topic)
		}
		locationReq.VehicleID = vehicleID
	}

	if err := s.ProcessLocationData(&locationReq); err != nil {
		return fmt.Errorf("failed to process location data for vehicle %s: %w", locationReq.VehicleID, err)
	}

	s.logger.WithFields(logrus.Fields{
		"vehicle_id": locationReq.VehicleID,
	}).Info("Successfully processed location update for vehicle")
	return nil
}

func (s *vehicleLocationService) extractVehicleIDFromTopic(topic string) string {

	parts := strings.Split(topic, "/")

	if len(parts) >= 5 && parts[1] == "fleet" && parts[2] == "vehicle" && parts[4] == "location" {
		return parts[3]
	}

	return ""
}

func (s *vehicleLocationService) GetLatestLocation(vehicleID string) (*dto.LocationResponse, error) {
	if vehicleID == "" {
		return nil, fmt.Errorf("vehicle ID cannot be empty")
	}

	location, err := s.repo.GetLatestByVehicleID(vehicleID)
	if err != nil {
		return nil, err
	}

	return &dto.LocationResponse{
		VehicleID: location.VehicleID,
		Latitude:  location.Latitude,
		Longitude: location.Longitude,
		Timestamp: location.Timestamp,
	}, nil
}

func (s *vehicleLocationService) GetLocationHistory(req *dto.LocationHistoryRequest) (*dto.LocationHistoryResponse, error) {

	if err := helpers.ValidateHistoryRequest(req); err != nil {
		return nil, err
	}

	locations, total, err := s.repo.GetHistoryByVehicleID(
		req.VehicleID,
		req.Start,
		req.End,
		req.Page,
		req.Limit,
	)
	if err != nil {
		return nil, err
	}

	locationResponses := make([]dto.LocationResponse, len(locations))
	for i, location := range locations {
		locationResponses[i] = dto.LocationResponse{
			VehicleID: location.VehicleID,
			Latitude:  location.Latitude,
			Longitude: location.Longitude,
			Timestamp: location.Timestamp,
		}
	}

	pagination := utils.CalculatePagination(req.Page, req.Limit, total)

	return &dto.LocationHistoryResponse{
		Data:       locationResponses,
		Pagination: pagination,
	}, nil
}

func (s *vehicleLocationService) CheckGeofenceAndPublish(location *model.VehicleLocation) error {

	geofenceCheck := utils.CheckGeofence(
		location.Latitude,
		location.Longitude,
		s.geofenceConf.CenterLat,
		s.geofenceConf.CenterLon,
		s.geofenceConf.Radius,
	)

	if geofenceCheck.IsInside {
		event := &dto.GeofenceEvent{
			VehicleID: location.VehicleID,
			Event:     "geofence_entry",
			Location: dto.Location{
				Latitude:  location.Latitude,
				Longitude: location.Longitude,
			},
			Timestamp: location.Timestamp,
			CreatedAt: time.Now(),
		}

		eventJSON, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("failed to marshal geofence event: %w", err)
		}

		if err := s.rabbitmqSvc.PublishGeofenceEvent(eventJSON); err != nil {
			return fmt.Errorf("failed to publish geofence event: %w", err)
		}

		s.logger.WithFields(logrus.Fields{
			"vehicle_id": location.VehicleID,
			"distance":   fmt.Sprintf("%.2fm", geofenceCheck.Distance),
		}).Info("Published geofence entry event for vehicle")
	}

	return nil
}
