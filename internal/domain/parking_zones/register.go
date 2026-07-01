package parkingzones

import (
	"SpotSync/internal/auth"
	"SpotSync/internal/config"
	"SpotSync/internal/middlewares"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RegisterRoutes(e *echo.Echo, db *gorm.DB, cfg *config.Config) {
	repo := NewRepository(db)
	jwtService := auth.NewJWTService(cfg.JwtSecret)
	svc := NewService(repo)
	handler := NewHandler(svc)

	api := e.Group("/api/v1/zones")

	api.POST("", handler.CreateParkingZone,
		middlewares.AuthMiddleware(jwtService),
		middlewares.RoleMiddleware("admin"))
	api.GET("", handler.GetParkingZones)
	api.GET("/:id", handler.GetParkingZoneByID)
	api.PUT("/:id", handler.UpdateParkingZone,
		middlewares.AuthMiddleware(jwtService),
		middlewares.RoleMiddleware("admin"))
	api.DELETE("/:id", handler.DeleteParkingZone,
		middlewares.AuthMiddleware(jwtService),
		middlewares.RoleMiddleware("admin"))
}
