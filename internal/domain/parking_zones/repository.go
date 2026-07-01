package parkingzones

import (
	"errors"

	"gorm.io/gorm"
)

var ErrParkingZoneNotFound = errors.New("parking zone not found")

type Repository interface {
	Create(parkingZone *ParkingZone) error
	GetAll() ([]*ParkingZone, error)
	GetByID(id uint) (*ParkingZone, error)
	Update(parkingZone *ParkingZone) error
	Delete(id uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(parkingZone *ParkingZone) error {
	return r.db.Create(parkingZone).Error
}

func (r *repository) GetAll() ([]*ParkingZone, error) {
	var parkingZones []*ParkingZone
	if err := r.db.Find(&parkingZones).Error; err != nil {
		return nil, err
	}
	return parkingZones, nil
}

func (r *repository) GetByID(id uint) (*ParkingZone, error) {
	var parkingZone ParkingZone
	if err := r.db.First(&parkingZone, id).Error; err != nil {
		return nil, err
	}
	return &parkingZone, nil
}

func (r *repository) Update(parkingZone *ParkingZone) error {
	return r.db.Save(parkingZone).Error
}

func (r *repository) Delete(id uint) error {
	return r.db.Delete(&ParkingZone{}, id).Error
}
