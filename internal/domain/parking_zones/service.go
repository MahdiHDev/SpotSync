package parkingzones

import "SpotSync/internal/domain/parking_zones/dto"

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}

func (s *service) CreateParkingZone(req dto.CreateRequest) (*dto.Response, error) {
	event := ParkingZone{
		Name:          req.Name,
		Type:          req.Type,
		TotalCapacity: req.TotalCapacity,
		PricePerHour:  req.PricePerHour,
	}

	if err := s.repo.Create(&event); err != nil {
		return nil, err
	}
	return event.ToResponse(), nil
}

func (s *service) GetParkingZones() ([]*dto.Response, error) {
	parkingZones, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	var responses []*dto.Response
	for _, parkingZone := range parkingZones {
		// count active reservations
		activeCount, err := s.repo.CountActiveReservations(parkingZone.ID)
		if err != nil {
			return nil, err
		}

		response := parkingZone.ToResponse()

		// Calculate available spots dynamically
		response.AvailableSpots = parkingZone.TotalCapacity - int(activeCount)

		responses = append(responses, response)
	}
	return responses, nil
}

func (s *service) GetParkingZoneByID(id uint) (*dto.Response, error) {
	parkingZone, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	activeCount, err := s.repo.CountActiveReservations(parkingZone.ID)
	if err != nil {
		return nil, err
	}

	response := parkingZone.ToResponse()
	response.AvailableSpots = parkingZone.TotalCapacity - int(activeCount)

	return response, nil
}

func (s *service) UpdateParkingZone(id uint, req dto.UpdateRequest) (*dto.Response, error) {
	parkingZone, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		parkingZone.Name = req.Name
	}
	if req.Type != "" {
		parkingZone.Type = req.Type
	}
	if req.TotalCapacity != 0 {
		parkingZone.TotalCapacity = req.TotalCapacity
	}
	if req.PricePerHour != 0 {
		parkingZone.PricePerHour = req.PricePerHour
	}

	if err := s.repo.Update(parkingZone); err != nil {
		return nil, err
	}
	return parkingZone.ToResponse(), nil
}

func (s *service) DeleteParkingZone(id uint) error {
	return s.repo.Delete(id)
}

func (s *service) deleteParkingZone(id uint) error {
	return s.repo.Delete(id)
}
