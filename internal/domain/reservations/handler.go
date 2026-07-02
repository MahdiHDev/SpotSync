package reservations

import (
	parkingzones "SpotSync/internal/domain/parking_zones"
	"SpotSync/internal/domain/reservations/dto"
	"SpotSync/internal/httpresponse"
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

type handler struct {
	service *service
}

func NewHandler(s *service) *handler {
	return &handler{service: s}
}

func getCurrentUserID(c *echo.Context) (uint, bool) {
	userId, ok := c.Get("user_id").(uint)
	return userId, ok
}

func reservationErrorResponse(c *echo.Context, err error) error {
	if errors.Is(err, ErrReservationNotFound) {
		return c.JSON(http.StatusNotFound, httpresponse.Error{
			Code:    http.StatusNotFound,
			Message: "Reservation not found",
		})
	}
	if errors.Is(err, parkingzones.ErrParkingZoneNotFound) {
		return c.JSON(http.StatusNotFound, httpresponse.Error{
			Code:    http.StatusNotFound,
			Message: "Parking zone not found",
		})
	}
	if errors.Is(err, ErrZoneFull) {
		return c.JSON(http.StatusConflict, httpresponse.Error{
			Code:    http.StatusConflict,
			Message: "Parking zone is at full capacity",
		})
	}
	if errors.Is(err, ErrReservationAlreadyCancelled) {
		return c.JSON(http.StatusConflict, httpresponse.Error{
			Code:    http.StatusConflict,
			Message: "Reservation is already cancelled",
		})
	}
	if errors.Is(err, ErrForbiddenReservationAccess) {
		return c.JSON(http.StatusForbidden, httpresponse.Error{
			Code:    http.StatusForbidden,
			Message: "You do not own this reservation",
		})
	}
	return c.JSON(http.StatusInternalServerError, httpresponse.Error{
		Code:    http.StatusInternalServerError,
		Message: "Something went wrong",
		Details: err.Error(),
	})
}

func (h *handler) CreateReservation(c *echo.Context) error {
	userId, ok := getCurrentUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, httpresponse.Error{
			Code:    http.StatusUnauthorized,
			Message: "Unauthorized",
		})
	}

	var req dto.CreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Invalid request payload",
			Details: err.Error(),
		})
	}
	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Validation failed",
			Details: err.Error(),
		})
	}

	response, err := h.service.CreateReservation(userId, req)
	if err != nil {
		return reservationErrorResponse(c, err)
	}
	return c.JSON(http.StatusCreated, httpresponse.Success{
		Success: true,
		Message: "Reservation confirmed successfully",
		Data:    response,
	})
}

func (h *handler) GetMyReservations(c *echo.Context) error {
	userId, ok := getCurrentUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, httpresponse.Error{
			Code:    http.StatusUnauthorized,
			Message: "Unauthorized",
		})
	}

	reservations, err := h.service.GetMyReservations(userId)
	if err != nil {
		return reservationErrorResponse(c, err)
	}
	return c.JSON(http.StatusOK, httpresponse.Success{
		Success: true,
		Message: "My reservations retrieved successfully",
		Data:    reservations,
	})
}

func (h *handler) CancelReservation(c *echo.Context) error {

	// Get current user ID from JWT claims (stored in context by AuthMiddleware)
	userID, ok := c.Get("user_id").(uint)
	if !ok {
		return c.JSON(http.StatusUnauthorized, httpresponse.Error{
			Code:    http.StatusUnauthorized,
			Message: "Unauthorized",
			Details: "Invalid or missing user information",
		})
	}

	// Get reservation ID from URL
	reservationID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Invalid reservation ID",
			Details: err.Error(),
		})
	}

	// Cancel reservation
	err = h.service.CancelReservation(uint(reservationID), userID)
	if err != nil {
		return reservationErrorResponse(c, err)
	}

	return c.JSON(http.StatusOK, httpresponse.Success{
		Success: true,
		Message: "Reservation cancelled successfully",
	})
}

func (h *handler) GetAllReservations(c *echo.Context) error {
	reservations, err := h.service.GetAllReservations()
	if err != nil {
		return reservationErrorResponse(c, err)
	}
	return c.JSON(http.StatusOK, httpresponse.Success{
		Success: true,
		Message: "All reservations retrieved successfully",
		Data:    reservations,
	})
}
