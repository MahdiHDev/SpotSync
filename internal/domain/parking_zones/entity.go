package parkingzones

import (
	"SpotSync/internal/domain/parking_zones/dto"

	"gorm.io/gorm"
)

const (
	General    = "general"
	EvCharging = "ev_charging"
	Covered    = "covered"
)

type ParkingZone struct {
	gorm.Model
	Name           string  `json:"name" gorm:"not null"`
	Type           string  `json:"type" gorm:"not null"`
	TotalCapacity  int     `json:"total_capacity" gorm:"not null"`
	AvailableSpots int     `json:"available_spots" gorm:"not null"`
	PricePerHour   float64 `json:"price_per_hour" gorm:"not null"`
}

func (e *ParkingZone) ToResponse() *dto.Response {
	return &dto.Response{
		ID:             e.ID,
		Name:           e.Name,
		Type:           e.Type,
		TotalCapacity:  e.TotalCapacity,
		AvailableSpots: e.AvailableSpots,
		PricePerHour:   e.PricePerHour,
		CreatedAt:      e.CreatedAt.String(),
		UpdatedAt:      e.UpdatedAt.String(),
	}
}
