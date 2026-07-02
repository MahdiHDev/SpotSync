package reservations

import (
	parkingzones "SpotSync/internal/domain/parking_zones"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrReservationNotFound         = errors.New("reservation not found")
	ErrZoneFull                    = errors.New("parking zone is at full capacity")
	ErrReservationAlreadyCancelled = errors.New("reservation already cancelled")
	ErrForbiddenReservationAccess  = errors.New("you do not own this reservation")
)

type Repository interface {
	CreateWithAvailableSpotsCheck(userId uint, zoneId uint, licensePlate string) (*Reservation, error)
	GetMyReservations(userId uint) ([]*Reservation, error)
	GetAllReservations() ([]*Reservation, error)
	CancelReservation(reservationId uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

/*
Feature: Create a reservation while checking for available spots in the parking zone.
This function creates a reservation for a user in a specific parking zone, but only if there are available spots. It uses a database transaction to ensure that the check for available spots and the creation of the reservation are atomic operations. If the parking zone is full, it returns an error indicating that the zone is at full capacity.

Steps:
1. Start a database transaction.
2. Lock the parking zone row to prevent concurrent modifications.
3. Check if the parking zone exists; if not, return an error.
4. Check if there are available spots in the parking zone; if not, return an error indicating that the zone is full.
5. Create a new reservation for the user in the specified parking zone.
6. Decrease the available spots in the parking zone by one.
7. Commit the transaction and return the created reservation.

Error Handling:
- If the parking zone does not exist, return ErrParkingZoneNotFound.
- If the parking zone is full, return ErrZoneFull.
- If any other database error occurs, return that error.
*/
// func (r *repository) CreateWithAvailableSpotsCheck(userId uint, zoneId uint, licensePlate string) (*Reservation, error) {
// 	var reservation Reservation

// 	err := r.db.Transaction(func(tx *gorm.DB) error {

// 		var parkingZone parkingzones.ParkingZone

// 		// Lock the parking zone row
// 		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
// 			First(&parkingZone, zoneId).Error; err != nil {

// 			if errors.Is(err, gorm.ErrRecordNotFound) {
// 				return parkingzones.ErrParkingZoneNotFound
// 			}

// 			return err
// 		}

// 		// Check available spots
// 		if parkingZone.AvailableSpots <= 0 {
// 			return ErrZoneFull
// 		}

// 		// Create reservation
// 		reservation = Reservation{
// 			UserID:       userId,
// 			ZoneID:       zoneId,
// 			LicensePlate: licensePlate,
// 			Status:       ReservationActive,
// 		}

// 		if err := tx.Create(&reservation).Error; err != nil {
// 			return err
// 		}

// 		// Decrease available spots
// 		parkingZone.AvailableSpots--

// 		if err := tx.Save(&parkingZone).Error; err != nil {
// 			return err
// 		}

// 		return nil
// 	})

// 	if err != nil {
// 		return nil, err
// 	}

// 	return &reservation, nil
// }

func (r *repository) CreateWithAvailableSpotsCheck(userId uint, zoneId uint, licensePlate string) (*Reservation, error) {
	var reservation Reservation

	err := r.db.Transaction(func(tx *gorm.DB) error {

		var parkingZone parkingzones.ParkingZone

		// Lock the parking zone row
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&parkingZone, zoneId).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return parkingzones.ErrParkingZoneNotFound
			}

			return err
		}

		// Count active reservations
		var activeReservations int64

		if err := tx.Model(&Reservation{}).
			Where("zone_id = ? AND status = ?", zoneId, ReservationActive).
			Count(&activeReservations).Error; err != nil {
			return err
		}

		// Check capacity
		if int(activeReservations) >= parkingZone.TotalCapacity {
			return ErrZoneFull
		}

		// Create reservation
		reservation = Reservation{
			UserID:       userId,
			ZoneID:       zoneId,
			LicensePlate: licensePlate,
			Status:       ReservationActive,
		}

		if err := tx.Create(&reservation).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &reservation, nil
}

func (r *repository) GetMyReservations(userID uint) ([]*Reservation, error) {
	var reservations []*Reservation

	err := r.db.
		Where("user_id = ?", userID).
		Find(&reservations).Error

	if err != nil {
		return nil, err
	}

	return reservations, nil
}

func (r *repository) CancelReservation(reservationId uint) error {
	var reservation Reservation

	err := r.db.First(&reservation, reservationId).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrReservationNotFound
		}
		return err
	}

	if reservation.Status == ReservationCancelled {
		return ErrReservationAlreadyCancelled
	}

	reservation.Status = ReservationCancelled

	err = r.db.Save(&reservation).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *repository) GetAllReservations() ([]*Reservation, error) {
	var reservations []*Reservation

	err := r.db.Find(&reservations).Error
	if err != nil {
		return nil, err
	}

	return reservations, nil
}
