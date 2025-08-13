package dto

import "time"

type LocationRequest struct {
	VehicleID string  `json:"vehicle_id" validate:"required,min=1,max=50"`
	Latitude  float64 `json:"latitude" validate:"required,min=-90,max=90"`
	Longitude float64 `json:"longitude" validate:"required,min=-180,max=180"`
	Timestamp int64   `json:"timestamp" validate:"required,min=1"`
}

type LocationResponse struct {
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

type LocationHistoryRequest struct {
	VehicleID string `params:"vehicle_id" validate:"required"`
	Start     int64  `query:"start" validate:"required,min=1"`
	End       int64  `query:"end" validate:"required,min=1"`
	Page      int    `query:"page" validate:"min=1"`
	Limit     int    `query:"limit" validate:"min=1,max=100"`
}

type LocationHistoryResponse struct {
	Data       []LocationResponse `json:"data"`
	Pagination PaginationMeta     `json:"pagination"`
}

type PaginationMeta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type GeofenceEvent struct {
	VehicleID string    `json:"vehicle_id"`
	Event     string    `json:"event"`
	Location  Location  `json:"location"`
	Timestamp int64     `json:"timestamp"`
	CreatedAt time.Time `json:"created_at"`
}

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}
