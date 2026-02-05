package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GEtBUsyliVn/booking/config"
	"github.com/GEtBUsyliVn/booking/internal/metrics"
	storage "github.com/GEtBUsyliVn/booking/internal/repository"
	"github.com/GEtBUsyliVn/booking/internal/repository/postgres"
	"github.com/GEtBUsyliVn/booking/internal/rest/handler"
	"github.com/GEtBUsyliVn/booking/internal/router"
	"github.com/GEtBUsyliVn/booking/internal/service"
	"github.com/GEtBUsyliVn/booking/internal/token"
	bookingWorker "github.com/GEtBUsyliVn/booking/internal/worker"
	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/prometheus/client_golang/prometheus"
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

	e, err := casbin.NewEnforcer("rbac.conf", "policy.csv")
	if err != nil {
		panic(err)
	}
	reg := prometheus.NewRegistry()
	m := metrics.New(reg)
	repo := postgres.NewRepository(db, logger)
	jwt, err := token.NewJWTMaker(cfg.Auth.SecretKey, cfg.Auth.JWTTtL)
	srvc := service.NewService(repo, logger, jwt)
	rms := handler.NewRoomsHandler(logger, srvc)
	booking := handler.NewBookingHandler(logger, srvc)
	validate := validator.New(validator.WithRequiredStructEnabled())
	users := handler.NewUsersHandler(logger, srvc, validate)
	login := handler.NewAuthHandler(logger, srvc)
	route := router.NewRouter(r, rms, booking, users, login, jwt, m, reg, e, logger)
	worker := bookingWorker.NewWorker(logger, repo)
	workerCtx, workerCancel := context.WithCancel(context.Background())
	go worker.Work(workerCtx, cfg.Scheduler.CleanupInterval)
	route.RegisterRoutes()
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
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
	workerCancel()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err = srv.Shutdown(ctx); err != nil {
		logger.Info("Server Shutdown")
		_ = srv.Close()
	}
	logger.Info("Server exiting")
}
