package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GEtBUsyliVn/booking/config"
	storage "github.com/GEtBUsyliVn/booking/internal/repository"
	"github.com/GEtBUsyliVn/booking/internal/repository/postgres"
	"github.com/GEtBUsyliVn/booking/internal/rest/handler"
	router "github.com/GEtBUsyliVn/booking/internal/router"
	"github.com/GEtBUsyliVn/booking/internal/service"
	"github.com/GEtBUsyliVn/booking/internal/token"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	_ "github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"
)

func main() {
	cfg := config.InitConfig()
	r := gin.Default()
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()
	db, err := storage.NewDB(cfg, logger)
	if err != nil {
		panic(err)
	}
	repo := postgres.NewRepository(db, logger)
	const secretKey = "73849120568493715296048371629504"
	jwt, err := token.NewJWTMaker(secretKey, time.Duration(time.Minute*1))
	srvc := service.NewService(repo, logger, jwt)
	rms := handler.NewRoomsHandler(logger, srvc)
	booking := handler.NewBookingHandler(logger, srvc)
	validate := validator.New(validator.WithRequiredStructEnabled())
	users := handler.NewUsersHandler(logger, srvc, validate)
	login := handler.NewAuthHandler(logger, srvc)
	route := router.NewRouter(r, rms, booking, users, login, jwt)
	route.RegisterRoutes()
	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	go func() {
		logger.Info("listen on :8080")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal(err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutdown Server ...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err = srv.Shutdown(ctx); err != nil {
		logger.Info("Server Shutdown")
		_ = srv.Close()
	}
	logger.Info("Server exiting")
}
