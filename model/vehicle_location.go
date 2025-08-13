package model

import (
	"time"

	"gorm.io/gorm"
)

type VehicleLocation struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	VehicleID string         `gorm:"type:varchar(50);not null;index" json:"vehicle_id"`
	Latitude  float64        `gorm:"type:decimal(10,8);not null" json:"latitude"`
	Longitude float64        `gorm:"type:decimal(11,8);not null" json:"longitude"`
	Timestamp int64          `gorm:"not null;index" json:"timestamp"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (VehicleLocation) TableName() string {
	return "vehicle_locations"
}
