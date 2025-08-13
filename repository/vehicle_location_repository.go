package repository

import (
	"fmt"

	"fleet-management-system/model"
	"fleet-management-system/utils"

	"gorm.io/gorm"
)

type VehicleLocationRepository interface {
	Create(location *model.VehicleLocation) error
	GetLatestByVehicleID(vehicleID string) (*model.VehicleLocation, error)
	GetHistoryByVehicleID(vehicleID string, start, end int64, page, limit int) ([]model.VehicleLocation, int, error)
	GetByTimeRange(start, end int64) ([]model.VehicleLocation, error)
}

type vehicleLocationRepository struct {
	db *gorm.DB
}

func NewVehicleLocationRepository(db *gorm.DB) VehicleLocationRepository {
	return &vehicleLocationRepository{
		db: db,
	}
}

func (r *vehicleLocationRepository) Create(location *model.VehicleLocation) error {
	if err := r.db.Create(location).Error; err != nil {
		return fmt.Errorf("failed to create vehicle location: %w", err)
	}
	return nil
}

func (r *vehicleLocationRepository) GetLatestByVehicleID(vehicleID string) (*model.VehicleLocation, error) {
	var location model.VehicleLocation
	err := r.db.Where("vehicle_id = ?", vehicleID).
		Order("timestamp DESC").
		First(&location).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("no location found for vehicle %s", vehicleID)
		}
		return nil, fmt.Errorf("failed to get latest location for vehicle %s: %w", vehicleID, err)
	}

	return &location, nil
}

func (r *vehicleLocationRepository) GetHistoryByVehicleID(vehicleID string, start, end int64, page, limit int) ([]model.VehicleLocation, int, error) {
	var locations []model.VehicleLocation
	var total int64

	page, limit = utils.ValidatePaginationParams(page, limit)
	offset := utils.CalculateOffset(page, limit)

	countQuery := r.db.Model(&model.VehicleLocation{}).
		Where("vehicle_id = ? AND timestamp >= ? AND timestamp <= ?", vehicleID, start, end)

	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count location history: %w", err)
	}

	query := r.db.Where("vehicle_id = ? AND timestamp >= ? AND timestamp <= ?", vehicleID, start, end).
		Order("timestamp DESC").
		Offset(offset).
		Limit(limit)

	if err := query.Find(&locations).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get location history for vehicle %s: %w", vehicleID, err)
	}

	return locations, int(total), nil
}

func (r *vehicleLocationRepository) GetByTimeRange(start, end int64) ([]model.VehicleLocation, error) {
	var locations []model.VehicleLocation

	err := r.db.Where("timestamp >= ? AND timestamp <= ?", start, end).
		Order("timestamp DESC").
		Find(&locations).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get locations by time range: %w", err)
	}

	return locations, nil
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.VehicleLocation{})
}
