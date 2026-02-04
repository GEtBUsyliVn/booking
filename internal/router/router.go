package router

import (
	"github.com/GEtBUsyliVn/booking/internal/rest"
	"github.com/GEtBUsyliVn/booking/internal/rest/handler"
	"github.com/GEtBUsyliVn/booking/internal/token"
	"github.com/gin-gonic/gin"
)

type Router struct {
	Router  *gin.Engine
	rooms   *handler.RoomHandler
	booking *handler.BookingHandler
	users   *handler.UsersHandler
	auth    *handler.AuthHandler
	jwt     *token.JWTMaker
}

func NewRouter(engine *gin.Engine, r *handler.RoomHandler,
	b *handler.BookingHandler, u *handler.UsersHandler, auth *handler.AuthHandler, maker *token.JWTMaker) *Router {
	return &Router{
		Router:  engine,
		rooms:   r,
		booking: b,
		users:   u,
		auth:    auth,
		jwt:     maker,
	}
}

func (r *Router) RegisterRoutes() {
	r.Router.POST("/login", r.auth.Auth)
	authRoutes := r.Router.Group("/").Use(rest.AuthMiddleware(r.jwt))
	authRoutes.POST("/rooms", r.rooms.CreateRoom)
	authRoutes.GET("/rooms", r.rooms.RoomsList)
	authRoutes.GET("/rooms/:id", r.rooms.GetRoom)
	authRoutes.DELETE("/rooms/:id", r.rooms.DeleteRoom)
	authRoutes.PUT("/rooms/:id", r.rooms.UpdateRoom)
	authRoutes.POST("/reserve", r.booking.CreateBooking)
	authRoutes.GET("/booking/list", r.booking.BookingList)
	authRoutes.DELETE("/booking/cancel/:id", r.booking.CancelBooking)
	authRoutes.PATCH("/booking/:id", r.booking.UpdateBooking)
	authRoutes.POST("/users", r.users.CreateUser)
	authRoutes.GET("/users", r.users.GetUsers)
	authRoutes.DELETE("/users/:id", r.users.DeleteUser)
}
