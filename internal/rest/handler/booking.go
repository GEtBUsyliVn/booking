package handler

import (
	"errors"
	"net/http"

	bookM "github.com/GEtBUsyliVn/booking/internal/model/booking"
	"github.com/GEtBUsyliVn/booking/internal/rest"
	"github.com/GEtBUsyliVn/booking/internal/rest/models/booking"
	"github.com/GEtBUsyliVn/booking/internal/service"
	"github.com/GEtBUsyliVn/booking/internal/token"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	//"github.com/google/uuid"

	"go.uber.org/zap"
)

type BookingHandler struct {
	log        *zap.Logger
	bookingSvc *service.ServiceBasic
}

func NewBookingHandler(logger *zap.Logger, svc *service.ServiceBasic) *BookingHandler {
	return &BookingHandler{
		log:        logger.Named("booking_handler"),
		bookingSvc: svc,
	}
}

func (h *BookingHandler) CreateBooking(c *gin.Context) {
	val, ok := c.Get("user")
	if !ok {
		c.JSON(http.StatusUnauthorized, rest.Err("unauthorized"))
		return
	}

	usr, ok := val.(*token.Payload)
	if !ok {
		c.JSON(http.StatusUnauthorized, rest.Err("invalid user type"))
		return
	}

	req := &booking.CreateBookingRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, rest.CommonError(err, "invalid request body"))
		return
	}

	book := &bookM.Booking{}
	book.UserId = usr.ID
	book.BindRestCreate(req)

	if err := h.bookingSvc.CreateBooking(c, book); err != nil {
		h.log.Error("failed to create booking", zap.Error(err))
		if errors.Is(err, service.ErrBookingIntersect) {
			c.JSON(http.StatusBadRequest, rest.Err("booking intersect"))
			return
		}

		if errors.Is(err, service.ErrBookingInPast) {
			c.JSON(http.StatusBadRequest, rest.Err("booking in past is not allowed"))
			return
		}
		c.JSON(http.StatusInternalServerError, rest.CommonError(err, "failed to create booking"))
		return
	}
	c.JSON(http.StatusCreated, book.Rest())
}

func (h *BookingHandler) BookingList(c *gin.Context) {
	req := &booking.FilterRest{}
	if err := c.ShouldBindQuery(req); err != nil {
		h.log.Error("invalid query parameters", zap.Error(err))
		c.JSON(http.StatusBadRequest, rest.CommonError(err, "invalid query parameters"))
		return
	}
	f := &bookM.BookingFilter{}
	f.BindRest(req)
	bookings, err := h.bookingSvc.GetBookings(c, f)
	if err != nil {
		h.log.Error("failed to get bookings", zap.Error(err))
		c.JSON(http.StatusInternalServerError, rest.CommonError(err, "failed to get bookings"))
	}
	resp := make([]*booking.BookingRest, 0, len(bookings))
	for _, v := range bookings {
		resp = append(resp, v.Rest())
	}
	c.JSON(http.StatusOK, resp)
}

func (h *BookingHandler) CancelBooking(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, rest.CommonError(err, "invalid booking id"))
		return
	}
	if err = h.bookingSvc.CancelBooking(c, id); err != nil {
		h.log.Error("failed to cancel booking", zap.Error(err))
		if errors.Is(err, service.ErrNotFound) {
			c.AbortWithStatusJSON(http.StatusNotFound, rest.Err("booking not found"))
			return
		}

		if errors.Is(err, service.ErrNoActiveBooking) {
			c.AbortWithStatusJSON(http.StatusBadRequest, rest.Err("active booking not found"))
			return
		}

		if errors.Is(err, service.ErrRoomNotFound) {
			c.AbortWithStatusJSON(http.StatusNotFound, rest.Err("room not found"))
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, rest.CommonError(err, "failed to cancel booking"))
		return
	}
	book, _ := h.bookingSvc.GetBooking(c, id)

	c.JSON(http.StatusCreated, book.Rest())
}

func (h *BookingHandler) UpdateBooking(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, rest.CommonError(err, "invalid booking id"))
		return
	}

	book, err := h.bookingSvc.GetBooking(c, id)
	if err != nil {
		h.log.Error("failed to get booking", zap.Error(err))
		if errors.Is(err, service.ErrNotFound) {
			c.AbortWithStatusJSON(http.StatusNotFound, rest.Err("booking not found"))
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, rest.CommonError(err, "failed to get booking"))
		return
	}

	req := &booking.UpdateBookingRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, rest.CommonError(err, "invalid request body"))
		return
	}

	book.BindRestUpdate(req)

	if err := h.bookingSvc.UpdateBooking(c, book); err != nil {
		h.log.Error("failed to update booking", zap.Error(err))
		if errors.Is(err, service.ErrBookingIntersect) {
			c.JSON(http.StatusBadRequest, rest.Err("booking intersect"))
			return
		}
		if errors.Is(err, service.ErrBookingStarted) {
			c.JSON(http.StatusBadRequest, rest.Err("booking already started"))
			return
		}

		if errors.Is(err, service.ErrBookingIntersect) {
			c.JSON(http.StatusBadRequest, rest.Err("booking intersect"))
			return
		}

		c.JSON(http.StatusInternalServerError, rest.CommonError(err, "failed to update booking"))
		return
	}
	b, _ := h.bookingSvc.GetBooking(c, id)
	c.JSON(http.StatusOK, b.Rest())
}
