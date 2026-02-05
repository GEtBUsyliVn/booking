package router

import (
	"github.com/GEtBUsyliVn/booking/internal/metrics"
	"github.com/GEtBUsyliVn/booking/internal/rest/handler"
	"github.com/GEtBUsyliVn/booking/internal/rest/middleware"
	"github.com/GEtBUsyliVn/booking/internal/token"
	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

type Router struct {
	router     *gin.Engine
	rooms      *handler.RoomHandler
	booking    *handler.BookingHandler
	users      *handler.UsersHandler
	auth       *handler.AuthHandler
	jwt        *token.JWTMaker
	metrics    *metrics.Metrics
	prometheus *prometheus.Registry
	enforcer   *casbin.Enforcer
	logger     *zap.Logger
}

func NewRouter(engine *gin.Engine, roomsHandler *handler.RoomHandler,
	b *handler.BookingHandler, u *handler.UsersHandler,
	a *handler.AuthHandler, jwt *token.JWTMaker,
	m *metrics.Metrics, rg *prometheus.Registry, e *casbin.Enforcer, l *zap.Logger) *Router {
	return &Router{
		router:     engine,
		rooms:      roomsHandler,
		booking:    b,
		users:      u,
		auth:       a,
		jwt:        jwt,
		metrics:    m,
		prometheus: rg,
		enforcer:   e,
		logger:     l,
	}
}

func (r *Router) RegisterRoutes() {

	api := r.router.Group("/api")
	api.POST("/login", r.auth.Auth)
	authRoutes := api.Group("/").
		Use(middleware.AuthMiddleware(r.jwt, r.enforcer, r.logger)).
		Use(middleware.Prometheus(r.metrics))
	authRoutes.Use(middleware.Prometheus(r.metrics))

	authRoutes.GET("/metrics", gin.WrapH(promhttp.HandlerFor(r.prometheus, promhttp.HandlerOpts{})))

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
