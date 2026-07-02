package reservations

import (
	"SpotSync/internal/auth"
	"SpotSync/internal/config"
	parkingzones "SpotSync/internal/domain/parking_zones"
	"SpotSync/internal/middlewares"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RegisterRoutes(e *echo.Echo, db *gorm.DB, cfg *config.Config) {
	reservationRepo := NewRepository(db)
	zoneRepo := parkingzones.NewRepository(db)
	svc := NewService(reservationRepo, zoneRepo)
	handler := NewHandler(svc)

	jwtService := auth.NewJWTService(cfg.JwtSecret)
	api := e.Group("/api/v1/reservations")
	api.POST("", handler.CreateReservation,
		middlewares.AuthMiddleware(jwtService),
		middlewares.RoleMiddleware("admin", "driver"))
	api.GET("/my-reservations", handler.GetMyReservations,
		middlewares.AuthMiddleware(jwtService),
		middlewares.RoleMiddleware("admin", "driver"))
	api.DELETE("/:id", handler.CancelReservation,
		middlewares.AuthMiddleware(jwtService),
		middlewares.RoleMiddleware("admin", "driver"))
	api.GET("", handler.GetAllReservations,
		middlewares.AuthMiddleware(jwtService),
		middlewares.RoleMiddleware("admin"))
}
