package route

import (
	"context"
	"time"

	"fleet-management-system/config"
	"fleet-management-system/controller"
	"fleet-management-system/helpers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/sirupsen/logrus"
)

type Router struct {
	app             *fiber.App
	vehicleHandler  *controller.VehicleLocationController
	rateLimitConfig config.RateLimitConfig
	logger          *logrus.Logger
	responseHelper  helpers.ResponseHelper
}

func NewRouter(
	vehicleHandler *controller.VehicleLocationController,
	rateLimitConfig config.RateLimitConfig,
	logger *logrus.Logger,
	responseHelper helpers.ResponseHelper,
) *Router {
	return &Router{
		vehicleHandler:  vehicleHandler,
		rateLimitConfig: rateLimitConfig,
		logger:          logger,
		responseHelper:  responseHelper,
	}
}

func (r *Router) Setup() *fiber.App {

	r.app = fiber.New(fiber.Config{
		AppName:      "Fleet Management API",
		ServerHeader: "Fiber",
		ErrorHandler: r.customErrorHandler,
		BodyLimit:    4 * 1024 * 1024,
	})

	r.setupMiddleware()

	r.setupRoutes()

	return r.app
}

func (r *Router) setupMiddleware() {

	r.app.Use(recover.New())

	r.app.Use(logger.New(logger.Config{
		Format:     "${time} ${status} - ${method} ${path} - ${ip} - ${latency}\n",
		TimeFormat: "2006-01-02 15:04:05",
		TimeZone:   "UTC",
	}))

	r.app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization,X-Requested-With",
	}))

	r.app.Use(limiter.New(limiter.Config{
		Max:        r.rateLimitConfig.Max,
		Expiration: time.Duration(r.rateLimitConfig.Duration) * time.Second,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return r.responseHelper.TooManyRequestsResponse(c, "Rate limit exceeded", nil)
		},
	}))
}

func (r *Router) setupRoutes() {

	r.app.Get("/health", r.vehicleHandler.HealthCheck)

	v1 := r.app.Group("/api/v1")

	vehicles := v1.Group("/vehicles")
	{

		vehicles.Get("/:vehicle_id/location", r.vehicleHandler.GetLatestLocation)

		vehicles.Get("/:vehicle_id/history", r.vehicleHandler.GetLocationHistory)
	}

	r.app.Use("*", func(c *fiber.Ctx) error {
		return r.responseHelper.NotFoundResponse(c, "Endpoint not found", nil)
	})
}

func (r *Router) customErrorHandler(c *fiber.Ctx, err error) error {

	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return r.responseHelper.ErrorResponse(c, code, message, err)
}

func (r *Router) GetApp() *fiber.App {
	return r.app
}

func (r *Router) Start(address string) error {
	return r.app.Listen(address)
}

func (r *Router) Shutdown() error {
	r.logger.Info("Initiating graceful shutdown of HTTP server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- r.app.Shutdown()
	}()

	select {
	case err := <-done:
		if err != nil {
			r.logger.WithError(err).Error("Error during HTTP server shutdown")
			return err
		}
		r.logger.Info("HTTP server shutdown completed successfully")
		return nil
	case <-ctx.Done():
		r.logger.Warn("HTTP server shutdown timeout exceeded (30s)")
		return ctx.Err()
	}
}
