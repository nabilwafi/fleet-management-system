package config

import (
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/streadway/amqp"
)

type RabbitMQService interface {
	Connect() error
	SetupExchangeAndQueue() error
	PublishGeofenceEvent(message []byte) error
	ConsumeGeofenceEvents(handler func([]byte) error) error
	Close() error
	IsConnected() bool
}

type rabbitmqService struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	config  RabbitMQConfig
	logger  *logrus.Logger
}

func NewRabbitMQService(conf RabbitMQConfig, loggerSvc LoggerService) RabbitMQService {
	return &rabbitmqService{
		config: conf,
		logger: loggerSvc.GetLogger(),
	}
}

// Connect to RabbitMQ
func (s *rabbitmqService) Connect() error {
	var err error

	s.conn, err = amqp.Dial(s.config.URL)
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	s.channel, err = s.conn.Channel()
	if err != nil {
		s.conn.Close()
		return fmt.Errorf("failed to open RabbitMQ channel: %w", err)
	}

	s.logger.WithField("url", s.config.URL).Info("Successfully connected to RabbitMQ")
	return nil
}

func (s *rabbitmqService) SetupExchangeAndQueue() error {
	if s.channel == nil {
		return fmt.Errorf("RabbitMQ channel is not initialized")
	}

	// Declare exchange
	err := s.channel.ExchangeDeclare(
		s.config.Exchange, // name
		"topic",           // type
		true,              // durable
		false,             // auto-deleted
		false,             // internal
		false,             // no-wait
		nil,               // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	// Declare queue
	queue, err := s.channel.QueueDeclare(
		s.config.Queue, // name
		true,           // durable
		false,          // delete when unused
		false,          // exclusive
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	// Bind queue to exchange
	err = s.channel.QueueBind(
		queue.Name,        // queue name
		"geofence.*",      // routing key
		s.config.Exchange, // exchange
		false,             // no-wait
		nil,               // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to bind queue: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"exchange": s.config.Exchange,
		"queue":    s.config.Queue,
	}).Info("Successfully setup RabbitMQ exchange and queue")
	return nil
}

func (s *rabbitmqService) PublishGeofenceEvent(message []byte) error {
	if s.channel == nil {
		return fmt.Errorf("RabbitMQ channel is not initialized")
	}

	err := s.channel.Publish(
		s.config.Exchange, // exchange
		"geofence.entry",  // routing key
		false,             // mandatory
		false,             // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         message,
			DeliveryMode: amqp.Persistent, // make message persistent
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish geofence event: %w", err)
	}

	s.logger.Info("Successfully published geofence event to RabbitMQ")
	return nil
}

func (s *rabbitmqService) ConsumeGeofenceEvents(handler func([]byte) error) error {
	if s.channel == nil {
		return fmt.Errorf("RabbitMQ channel is not initialized")
	}

	// Set QoS to process one message at a time
	err := s.channel.Qos(
		1,     // prefetch count
		0,     // prefetch size
		false, // global
	)
	if err != nil {
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	// Start consuming
	msgs, err := s.channel.Consume(
		s.config.Queue, // queue
		"",             // consumer
		false,          // auto-ack
		false,          // exclusive
		false,          // no-local
		false,          // no-wait
		nil,            // args
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	s.logger.WithField("queue", s.config.Queue).Info("Started consuming geofence events from queue")

	go func() {
		for msg := range msgs {
			s.logger.WithField("message", string(msg.Body)).Info("Received geofence event")

			if err := handler(msg.Body); err != nil {
				s.logger.WithError(err).Error("Failed to process geofence event")

				msg.Nack(false, true)
			} else {
				s.logger.Info("Successfully processed geofence event")
				// Acknowledge the message
				msg.Ack(false)
			}
		}
	}()

	return nil
}

func (s *rabbitmqService) Close() error {
	if s.channel != nil {
		if err := s.channel.Close(); err != nil {
			s.logger.WithError(err).Error("Error closing RabbitMQ channel")
		}
	}

	if s.conn != nil {
		if err := s.conn.Close(); err != nil {
			return fmt.Errorf("failed to close RabbitMQ connection: %w", err)
		}
	}

	s.logger.Info("Closed RabbitMQ connection")
	return nil
}

func (s *rabbitmqService) IsConnected() bool {
	return s.conn != nil && !s.conn.IsClosed()
}
