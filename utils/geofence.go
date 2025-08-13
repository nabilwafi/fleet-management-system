package utils

import (
	"math"
)

// CalculateDistance calculates distance using Haversine formula
// Returns distance in meters
func CalculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371000 // Earth radius in meters

	// Convert degrees to radians
	lat1Rad := lat1 * math.Pi / 180
	lon1Rad := lon1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	lon2Rad := lon2 * math.Pi / 180

	// Calculate differences
	dLat := lat2Rad - lat1Rad
	dLon := lon2Rad - lon1Rad

	// Haversine formula
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

func IsWithinGeofence(lat, lon, centerLat, centerLon, radius float64) bool {
	distance := CalculateDistance(lat, lon, centerLat, centerLon)
	return distance <= radius
}

type GeofenceCheck struct {
	IsInside bool    `json:"is_inside"`
	Distance float64 `json:"distance"`
}

func CheckGeofence(lat, lon, centerLat, centerLon, radius float64) GeofenceCheck {
	distance := CalculateDistance(lat, lon, centerLat, centerLon)
	return GeofenceCheck{
		IsInside: distance <= radius,
		Distance: distance,
	}
}
