package config

import (
	"fmt"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/sirupsen/logrus"
)

type MQTTService interface {
	Connect() error
	Subscribe(topic string, qos byte, handler func(payload []byte, topic string)) error
	Publish(topic string, qos byte, payload []byte) error
	Disconnect()
	IsConnected() bool
}

type mqttService struct {
	client mqtt.Client
	config MQTTConfig
	logger *logrus.Logger
}

func NewMQTTService(conf MQTTConfig, loggerSvc LoggerService) MQTTService {
	return &mqttService{
		config: conf,
		logger: loggerSvc.GetLogger(),
	}
}

// Connect to MQTT broker
func (s *mqttService) Connect() error {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(s.config.Broker)
	opts.SetClientID(s.config.ClientID)
	opts.SetCleanSession(true)
	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(10 * time.Second)
	opts.SetKeepAlive(30 * time.Second)
	opts.SetPingTimeout(5 * time.Second)
	opts.SetWriteTimeout(5 * time.Second)

	if s.config.Username != "" {
		opts.SetUsername(s.config.Username)
	}
	if s.config.Password != "" {
		opts.SetPassword(s.config.Password)
	}

	opts.SetOnConnectHandler(func(client mqtt.Client) {
		s.logger.Info("Connected to MQTT broker")
	})

	opts.SetConnectionLostHandler(func(client mqtt.Client, err error) {
		s.logger.WithError(err).Error("Connection to MQTT broker lost")
	})

	opts.SetReconnectingHandler(func(client mqtt.Client, opts *mqtt.ClientOptions) {
		s.logger.Info("Attempting to reconnect to MQTT broker...")
	})

	s.client = mqtt.NewClient(opts)
	token := s.client.Connect()
	token.Wait()

	if token.Error() != nil {
		return fmt.Errorf("failed to connect to MQTT broker: %w", token.Error())
	}

	s.logger.WithField("broker", s.config.Broker).Info("Successfully connected to MQTT broker")
	return nil
}

func (s *mqttService) Subscribe(topic string, qos byte, handler func(payload []byte, topic string)) error {
	if !s.client.IsConnected() {
		return fmt.Errorf("MQTT client is not connected")
	}

	token := s.client.Subscribe(topic, qos, func(client mqtt.Client, msg mqtt.Message) {
		handler(msg.Payload(), msg.Topic())
	})

	token.Wait()
	if token.Error() != nil {
		return fmt.Errorf("failed to subscribe to topic %s: %w", topic, token.Error())
	}

	s.logger.WithField("topic", topic).Info("Successfully subscribed to MQTT topic")
	return nil
}

func (s *mqttService) Publish(topic string, qos byte, payload []byte) error {
	if !s.client.IsConnected() {
		return fmt.Errorf("MQTT client is not connected")
	}

	token := s.client.Publish(topic, qos, false, payload)
	token.Wait()
	if token.Error() != nil {
		return fmt.Errorf("failed to publish to topic %s: %w", topic, token.Error())
	}

	s.logger.WithField("topic", topic).Info("Successfully published message to MQTT topic")
	return nil
}

func (s *mqttService) Disconnect() {
	if s.client != nil && s.client.IsConnected() {
		s.client.Disconnect(250)
		s.logger.Info("Disconnected from MQTT broker")
	}
}

func (s *mqttService) IsConnected() bool {
	return s.client != nil && s.client.IsConnected()
}
