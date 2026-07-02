package server

import (
	"SpotSync/internal/config"
	parkingzones "SpotSync/internal/domain/parking_zones"
	"SpotSync/internal/domain/reservations"
	"SpotSync/internal/domain/users"
	"SpotSync/internal/seed"
	"fmt"
	"log"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"gorm.io/gorm"
)

// import (
// 	"fmt"
// 	"gotickets/internal/config"
// 	"gotickets/internal/domain/booking"
// 	"gotickets/internal/domain/event"
// 	"gotickets/internal/domain/user"
// 	"net/http"

// 	"github.com/go-playground/validator/v10"
// 	"github.com/labstack/echo/v5"
// 	"github.com/labstack/echo/v5/middleware"
// 	"gorm.io/gorm"
// )

// type CustomValidator struct {
// 	validator *validator.Validate
// }

// func (cv *CustomValidator) Validate(i any) error {
// 	if err := cv.validator.Struct(i); err != nil {
// 		// Optionally, you could return the error to give each route more control over the status code
// 		return echo.ErrBadRequest.Wrap(err)
// 	}
// 	return nil
// }

type CustomValidator struct {
	validator *validator.Validate
}

func (cv *CustomValidator) Validate(i any) error {
	return cv.validator.Struct(i)
}

func Start(db *gorm.DB, cfg *config.Config) {
	db.AutoMigrate(&users.User{}, &parkingzones.ParkingZone{}, &reservations.Reservation{}) // Auto-migrate the User and ParkingZone models

	if err := seed.SeedAdmin(db); err != nil {
		log.Fatal(err)
	}

	e := echo.New()
	e.Validator = &CustomValidator{validator: validator.New()}
	e.Use(middleware.RequestLogger())

	e.GET("/health", func(c *echo.Context) error {
		return c.String(http.StatusOK, "running")
	})

	//routes
	users.RegisterRoutes(e, db, cfg)
	parkingzones.RegisterRoutes(e, db, cfg)
	reservations.RegisterRoutes(e, db, cfg)

	port := fmt.Sprintf(":%s", cfg.Port)
	if err := e.Start(port); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
