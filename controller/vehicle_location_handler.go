package controller

import (
	"time"

	"fleet-management-system/helpers"
	"fleet-management-system/service"

	"github.com/gofiber/fiber/v2"
)

type VehicleLocationController struct {
	locationService service.VehicleLocationService
	responseHelper  helpers.ResponseHelper
}

func NewVehicleLocationController(locationService service.VehicleLocationService, responseHelper helpers.ResponseHelper) *VehicleLocationController {
	return &VehicleLocationController{
		locationService: locationService,
		responseHelper:  responseHelper,
	}
}

func (h *VehicleLocationController) GetLatestLocation(c *fiber.Ctx) error {

	vehicleID := c.Params("vehicle_id")
	if vehicleID == "" {
		return h.responseHelper.BadRequestResponse(c, "Vehicle ID is required", nil)
	}

	location, err := h.locationService.GetLatestLocation(vehicleID)
	if err != nil {
		return h.responseHelper.NotFoundResponse(c, "Vehicle location not found", err)
	}

	return h.responseHelper.SuccessResponse(c, "Latest location retrieved successfully", location)
}

func (h *VehicleLocationController) GetLocationHistory(c *fiber.Ctx) error {

	req, err := helpers.ParseAndValidateLocationHistory(c)
	if err != nil {
		return h.responseHelper.BadRequestResponse(c, "Validation error", err)
	}

	history, err := h.locationService.GetLocationHistory(req)
	if err != nil {
		return h.responseHelper.InternalServerErrorResponse(c, "Failed to retrieve location history", err)
	}

	return c.Status(200).JSON(fiber.Map{
		"success":    true,
		"message":    "Location history retrieved successfully",
		"data":       history.Data,
		"pagination": history.Pagination,
	})
}

func (h *VehicleLocationController) HealthCheck(c *fiber.Ctx) error {
	healthData := map[string]interface{}{
		"status":    "healthy",
		"service":   "fleet-management-api",
		"timestamp": time.Now(),
	}

	return h.responseHelper.SuccessResponse(c, "Service is healthy", healthData)
}
