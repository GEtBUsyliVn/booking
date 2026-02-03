package router

import (
	"github.com/GEtBUsyliVn/booking/internal/rest/handler"
	"github.com/gin-gonic/gin"
)

type Router struct {
	Router  *gin.Engine
	rooms   *handler.RoomHandler
	booking *handler.BookingHandler
}

func NewRouter(engine *gin.Engine, room *handler.RoomHandler, booking *handler.BookingHandler) *Router {
	return &Router{
		Router:  engine,
		rooms:   room,
		booking: booking,
	}
}

func (r *Router) RegisterRoutes() {
	r.Router.POST("/rooms", r.rooms.CreateRoom)
	r.Router.GET("/rooms", r.rooms.RoomsList)
	r.Router.GET("/rooms/:id", r.rooms.GetRoom)
	r.Router.DELETE("/rooms/:id", r.rooms.DeleteRoom)
	r.Router.PUT("/rooms/:id", r.rooms.UpdateRoom)
	r.Router.POST("/reserve", r.booking.CreateBooking)
	r.Router.GET("/booking/list", r.booking.BookingList)
	r.Router.DELETE("/booking/cancel/:id", r.booking.CancelBooking)
	r.Router.PATCH("/booking/:id", r.booking.UpdateBooking)
}
