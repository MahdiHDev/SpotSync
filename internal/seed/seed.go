package seed

import (
	"SpotSync/internal/domain/users"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	roleAdmin = "admin"
)

func SeedAdmin(db *gorm.DB) error {
	var admin users.User

	err := db.Where("email = ?", "admin@spotsync.com").First(&admin).Error

	if err == nil {
		// Admin already exists
		fmt.Println("Admin user already exists. Skipping seeding.")
		return nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		// Some unexpected database error occurred
		fmt.Printf("Error checking for existing admin user: %v\n", err)
		return err
	}

	if err != gorm.ErrRecordNotFound {
		return err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte("admin123"),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	admin = users.User{
		Name:     "Administrator",
		Email:    "admin@spotsync.com",
		Password: string(hashedPassword),
		Role:     roleAdmin,
	}

	fmt.Println("Seeding admin user...")

	return db.Create(&admin).Error
}
