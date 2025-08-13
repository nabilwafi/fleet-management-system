package helpers

import (
	"fmt"
	"strings"

	"fleet-management-system/dto"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var validate *validator.Validate

func InitValidator() {
	validate = validator.New()
}

func ValidateStruct(s interface{}) error {
	if validate == nil {
		InitValidator()
	}

	err := validate.Struct(s)
	if err != nil {
		return formatValidationError(err)
	}
	return nil
}

func ValidateLocationRequest(req *dto.LocationRequest) error {
	if err := ValidateStruct(req); err != nil {
		return err
	}

	if req.VehicleID == "" {
		return fmt.Errorf("vehicle_id cannot be empty")
	}

	if req.Latitude < -90 || req.Latitude > 90 {
		return fmt.Errorf("latitude must be between -90 and 90")
	}

	if req.Longitude < -180 || req.Longitude > 180 {
		return fmt.Errorf("longitude must be between -180 and 180")
	}

	if req.Timestamp <= 0 {
		return fmt.Errorf("timestamp must be a positive integer")
	}

	return nil
}

func ValidateHistoryRequest(req *dto.LocationHistoryRequest) error {
	if err := ValidateStruct(req); err != nil {
		return err
	}

	if req.Start >= req.End {
		return fmt.Errorf("start time must be before end time")
	}

	if req.Page <= 0 {
		req.Page = 1
	}

	if req.Limit <= 0 {
		req.Limit = 10
	} else if req.Limit > 100 {
		req.Limit = 100
	}

	return nil
}

func formatValidationError(err error) error {
	var errors []string

	for _, err := range err.(validator.ValidationErrors) {
		field := strings.ToLower(err.Field())
		tag := err.Tag()
		param := err.Param()

		switch tag {
		case "required":
			errors = append(errors, fmt.Sprintf("%s is required", field))
		case "min":
			errors = append(errors, fmt.Sprintf("%s must be at least %s", field, param))
		case "max":
			errors = append(errors, fmt.Sprintf("%s must be at most %s", field, param))
		case "email":
			errors = append(errors, fmt.Sprintf("%s must be a valid email", field))
		default:
			errors = append(errors, fmt.Sprintf("%s is invalid", field))
		}
	}

	return fmt.Errorf(strings.Join(errors, ", "))
}

func ParseAndValidateLocationHistory(c *fiber.Ctx) (*dto.LocationHistoryRequest, error) {
	req := &dto.LocationHistoryRequest{
		VehicleID: c.Params("vehicle_id"),
		Page:      1,
		Limit:     10,
	}

	if err := c.QueryParser(req); err != nil {
		return nil, fmt.Errorf("failed to parse query parameters: %v", err)
	}

	if err := ValidateHistoryRequest(req); err != nil {
		return nil, err
	}

	return req, nil
}
