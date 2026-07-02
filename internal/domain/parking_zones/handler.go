package parkingzones

import (
	"SpotSync/internal/domain/parking_zones/dto"
	"SpotSync/internal/httpresponse"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
)

type handler struct {
	service *service
}

func NewHandler(service *service) *handler {
	return &handler{service: service}
}

func parkingZoneErrorResponse(c *echo.Context, err error) error {
	if errors.Is(err, ErrParkingZoneNotFound) {
		return c.JSON(http.StatusNotFound, httpresponse.Error{
			Code:    http.StatusNotFound,
			Message: "Parking zone not found",
		})
	}

	return c.JSON(http.StatusInternalServerError, httpresponse.Error{
		Code:    http.StatusInternalServerError,
		Message: "Something went wrong",
		Details: err.Error(),
	})

}

func (h *handler) CreateParkingZone(c *echo.Context) error {
	var req dto.CreateRequest // input

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Invalid request payload",
			Details: err.Error(),
		})
	}

	if req == (dto.CreateRequest{}) {
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Invalid request payload",
			Details: "Request body is empty",
		})
	}

	if err := c.Validate(&req); err != nil {

		if validationErrors, ok := err.(validator.ValidationErrors); ok {

			for _, fieldErr := range validationErrors {

				fmt.Printf("%+v\n", fieldErr)
				switch fieldErr.Field() {

				case "Type":
					return c.JSON(http.StatusBadRequest, httpresponse.Error{
						Code:    http.StatusBadRequest,
						Message: "Validation failed",
						Details: "Type must be one of: general, ev_charging, or covered",
					})

				case "TotalCapacity":
					return c.JSON(http.StatusBadRequest, httpresponse.Error{
						Code:    http.StatusBadRequest,
						Message: "Validation failed ",
						Details: "Total capacity must be greater than 0",
					})
				}
			}
		}

		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Validation failed",
			Details: err.Error(),
		})
	}

	response, err := h.service.CreateParkingZone(req)
	if err != nil {
		return parkingZoneErrorResponse(c, err)
	}

	// return c.JSON(http.StatusCreated, response)

	return c.JSON(http.StatusCreated, httpresponse.Success{
		Success: true,
		Message: "Parking zone created successfully",
		Data:    response,
	})

}

func (h *handler) GetParkingZones(c *echo.Context) error {
	parkingZones, err := h.service.GetParkingZones()
	if err != nil {
		return parkingZoneErrorResponse(c, err)
	}

	return c.JSON(http.StatusOK, httpresponse.Success{
		Success: true,
		Message: "Parking zones retrieved successfully",
		Data:    parkingZones,
	})
}

func (h *handler) GetParkingZoneByID(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Invalid parking zone ID",
			Details: err.Error(),
		})
	}

	parkingZone, err := h.service.GetParkingZoneByID(uint(id))

	if err != nil {
		return parkingZoneErrorResponse(c, err)
	}

	// return c.JSON(http.StatusOK, parkingZone)

	return c.JSON(http.StatusCreated, httpresponse.Success{
		Success: true,
		Message: "Parking zone retrieved successfully",
		Data:    parkingZone,
	})
}

func (h *handler) UpdateParkingZone(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Invalid parking zone ID",
			Details: err.Error(),
		})
	}

	var req dto.UpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Invalid request payload",
			Details: err.Error(),
		})
	}

	if err := c.Validate(&req); err != nil {

		if validationErrors, ok := err.(validator.ValidationErrors); ok {

			for _, fieldErr := range validationErrors {

				fmt.Printf("%+v\n", fieldErr)
				switch fieldErr.Field() {

				case "Type":
					return c.JSON(http.StatusBadRequest, httpresponse.Error{
						Code:    http.StatusBadRequest,
						Message: "Validation failed",
						Details: "Type must be one of: general, ev_charging, or covered",
					})

				case "TotalCapacity":
					return c.JSON(http.StatusBadRequest, httpresponse.Error{
						Code:    http.StatusBadRequest,
						Message: "Validation failed ",
						Details: "Total capacity must be greater than 0",
					})
				}
			}
		}

		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Validation failed",
			Details: err.Error(),
		})
	}

	// if err := c.Validate(&req); err != nil {
	// 	fmt.Printf("Type: %T\n", err)
	// 	fmt.Printf("Value: %+v\n", err)

	// 	return c.JSON(http.StatusBadRequest, httpresponse.Error{
	// 		Code:    http.StatusBadRequest,
	// 		Message: "Validation failed",
	// 		Details: err.Error(),
	// 	})
	// }

	response, err := h.service.UpdateParkingZone(uint(id), req)
	if err != nil {
		return parkingZoneErrorResponse(c, err)
	}

	return c.JSON(http.StatusOK, response)
}

func (h *handler) DeleteParkingZone(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Invalid parking zone ID",
			Details: err.Error(),
		})
	}

	if err := h.service.DeleteParkingZone(uint(id)); err != nil {
		return parkingZoneErrorResponse(c, err)
	}

	return c.NoContent(http.StatusNoContent)
}
