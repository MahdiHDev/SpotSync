package reservations

import (
	parkingzones "SpotSync/internal/domain/parking_zones"
	"SpotSync/internal/domain/reservations/dto"
)

type service struct {
	reservationRepo Repository
	zoneRepo        parkingzones.Repository
}

func NewService(reservationRepo Repository, zoneRepo parkingzones.Repository) *service {
	return &service{
		reservationRepo: reservationRepo,
		zoneRepo:        zoneRepo,
	}
}

func (s *service) CreateReservation(userId uint, req dto.CreateRequest) (*dto.Response, error) {
	reservation, err := s.reservationRepo.CreateWithAvailableSpotsCheck(userId, req.ZoneID, req.LicensePlate)
	if err != nil {
		return nil, err
	}
	return reservation.ToResponse(), nil
}

func (s *service) GetMyReservations(userId uint) ([]*dto.Response, error) {
	reservations, err := s.reservationRepo.GetMyReservations(userId)
	if err != nil {
		return nil, err
	}
	responses := make([]*dto.Response, len(reservations))
	for i, res := range reservations {
		responses[i] = res.ToResponse()
	}
	return responses, nil
}

func (s *service) CancelReservation(reservationId uint, userId uint) error {
	// Get all reservations of the logged-in user
	reservations, err := s.reservationRepo.GetMyReservations(userId)
	if err != nil {
		return err
	}

	var reservationToCancel *Reservation

	for _, res := range reservations {
		if res.ID == reservationId {
			reservationToCancel = res
			break
		}
	}

	// Reservation was not found among this user's reservations
	if reservationToCancel == nil {
		return ErrForbiddenReservationAccess
	}

	if reservationToCancel.Status == ReservationCancelled {
		return ErrReservationAlreadyCancelled
	}

	return s.reservationRepo.CancelReservation(reservationId)
}

func (s *service) GetAllReservations() ([]*dto.Response, error) {
	reservations, err := s.reservationRepo.GetAllReservations()
	if err != nil {
		return nil, err
	}
	responses := make([]*dto.Response, len(reservations))
	for i, res := range reservations {
		responses[i] = res.ToResponse()
	}
	return responses, nil
}
