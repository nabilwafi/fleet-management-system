package helpers

import (
	"net/http"

	"fleet-management-system/config"
	"fleet-management-system/dto"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

// responseHelper holds the logger
type responseHelper struct {
	logger *logrus.Logger
}

// ResponseHelper interface for response functions
type ResponseHelper interface {
	SuccessResponse(c *fiber.Ctx, message string, data interface{}) error
	CreatedResponse(c *fiber.Ctx, message string, data interface{}) error
	ErrorResponse(c *fiber.Ctx, statusCode int, message string, err error) error
	BadRequestResponse(c *fiber.Ctx, message string, err error) error
	NotFoundResponse(c *fiber.Ctx, message string, err error) error
	InternalServerErrorResponse(c *fiber.Ctx, message string, err error) error
	UnauthorizedResponse(c *fiber.Ctx, message string, err error) error
	ForbiddenResponse(c *fiber.Ctx, message string, err error) error
	TooManyRequestsResponse(c *fiber.Ctx, message string, err error) error
	ValidationErrorResponse(c *fiber.Ctx, err error) error
}

// NewResponseHelper creates a new response helper
func NewResponseHelper(loggerSvc config.LoggerService) ResponseHelper {
	return &responseHelper{
		logger: loggerSvc.GetLogger(),
	}
}

// SuccessResponse sends a successful API response
func (rh *responseHelper) SuccessResponse(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(http.StatusOK).JSON(dto.APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// CreatedResponse sends a created response
func (rh *responseHelper) CreatedResponse(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(http.StatusCreated).JSON(dto.APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// ErrorResponse sends an error response
func (rh *responseHelper) ErrorResponse(c *fiber.Ctx, statusCode int, message string, err error) error {
	response := dto.APIResponse{
		Success: false,
		Message: message,
	}

	if err != nil {
		response.Error = err.Error()
		// Log the error for debugging
		rh.logger.WithFields(logrus.Fields{
			"status_code": statusCode,
			"message":     message,
			"error":       err,
		}).Error("API Error Response")
	}

	return c.Status(statusCode).JSON(response)
}

// BadRequestResponse sends a bad request response
func (rh *responseHelper) BadRequestResponse(c *fiber.Ctx, message string, err error) error {
	return rh.ErrorResponse(c, http.StatusBadRequest, message, err)
}

// NotFoundResponse sends a not found response
func (rh *responseHelper) NotFoundResponse(c *fiber.Ctx, message string, err error) error {
	return rh.ErrorResponse(c, http.StatusNotFound, message, err)
}

// InternalServerErrorResponse sends an internal server error response
func (rh *responseHelper) InternalServerErrorResponse(c *fiber.Ctx, message string, err error) error {
	return rh.ErrorResponse(c, http.StatusInternalServerError, message, err)
}

// UnauthorizedResponse sends an unauthorized response
func (rh *responseHelper) UnauthorizedResponse(c *fiber.Ctx, message string, err error) error {
	return rh.ErrorResponse(c, http.StatusUnauthorized, message, err)
}

// ForbiddenResponse sends a forbidden response
func (rh *responseHelper) ForbiddenResponse(c *fiber.Ctx, message string, err error) error {
	return rh.ErrorResponse(c, http.StatusForbidden, message, err)
}

// ValidationErrorResponse sends a validation error response
func (rh *responseHelper) ValidationErrorResponse(c *fiber.Ctx, err error) error {
	return rh.BadRequestResponse(c, "Validation error", err)
}

// TooManyRequestsResponse sends a rate limit exceeded response
func (rh *responseHelper) TooManyRequestsResponse(c *fiber.Ctx, message string, err error) error {
	return rh.ErrorResponse(c, http.StatusTooManyRequests, message, err)
}



// PaginatedResponse sends a paginated response
func (rh *responseHelper) PaginatedResponse(c *fiber.Ctx, message string, data interface{}, pagination dto.PaginationMeta) error {
	responseData := map[string]interface{}{
		"data":       data,
		"pagination": pagination,
	}

	return rh.SuccessResponse(c, message, responseData)
}