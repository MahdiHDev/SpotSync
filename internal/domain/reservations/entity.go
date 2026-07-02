package reservations

import (
	"SpotSync/internal/domain/reservations/dto"

	"gorm.io/gorm"
)

/*

Table 3: reservations
Field	Requirement (Plain Text)
id	Auto-incrementing unique identifier for each reservation
user_id	References the driver who made the booking (Foreign Key)
zone_id	References the parking zone booked (Foreign Key)
license_plate	The vehicle's license plate, must be provided, max 15 chars
status	Current state, defaults to active. Must be active, completed, or cancelled
created_at	Timestamp marking when the reservation was created, auto-generated
updated_at	Timestamp marking when the reservation was last updated, auto-refreshed

*/

const (
	ReservationActive    = "active"
	ReservationCancelled = "cancelled"
)

type Reservation struct {
	gorm.Model
	UserID       uint   `json:"user_id" gorm:"not null"`
	ZoneID       uint   `json:"zone_id" gorm:"not null"`
	LicensePlate string `json:"license_plate" gorm:"type:varchar(20);not null"`
	Status       string `json:"status" gorm:"type:varchar(50);not null default:'active'"`
}

func (r *Reservation) ToResponse() *dto.Response {
	return &dto.Response{
		ID:           r.ID,
		UserID:       r.UserID,
		ZoneID:       r.ZoneID,
		LicensePlate: r.LicensePlate,
		Status:       r.Status,
		CreatedAt:    r.CreatedAt.String(),
		UpdatedAt:    r.UpdatedAt.String(),
	}
}
