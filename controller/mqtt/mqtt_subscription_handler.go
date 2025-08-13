package mqtt

import (
	"fmt"

	"fleet-management-system/config"
	"fleet-management-system/service"
	"github.com/sirupsen/logrus"
)


type MQTTSubscriptionHandler struct {
	locationService service.VehicleLocationService
	logger         *logrus.Logger
}


func NewMQTTSubscriptionHandler(locationService service.VehicleLocationService, loggerSvc config.LoggerService) *MQTTSubscriptionHandler {
	return &MQTTSubscriptionHandler{
		locationService: locationService,
		logger:         loggerSvc.GetLogger(),
	}
}



func (h *MQTTSubscriptionHandler) SubscribeToLocationUpdates(mqttService config.MQTTService) error {
	if !mqttService.IsConnected() {
		return fmt.Errorf("MQTT client is not connected")
	}

	
	topic := "/fleet/vehicle/+/location"
	qos := byte(1) // at least once delivery

	if err := mqttService.Subscribe(topic, qos, func(payload []byte, receivedTopic string) {
		
		if err := h.locationService.HandleLocationMessage(payload, receivedTopic); err != nil {
			h.logger.WithError(err).Error("Failed to handle location message")
		}
	}); err != nil {
		return fmt.Errorf("failed to subscribe to topic %s: %w", topic, err)
	}

	h.logger.WithField("topic", topic).Info("Successfully subscribed to MQTT topic")
	return nil
}