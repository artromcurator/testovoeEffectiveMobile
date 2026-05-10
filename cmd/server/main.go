// Package main is the entrypoint for the Subscriptions Service.
//
// @title           Subscriptions Service API
// @version         1.0
// @description     REST service for aggregating data about online user subscriptions.
// @contact.name    Zhuravlev Maxim
// @host            localhost:8080
// @BasePath        /api/v1
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/forIinRanger/subscriptions-service/docs" // swag generated
	"github.com/forIinRanger/subscriptions-service/internal/config"
	"github.com/forIinRanger/subscriptions-service/internal/handler"
	"github.com/forIinRanger/subscriptions-service/internal/middleware"
	"github.com/forIinRanger/subscriptions-service/internal/repository"
	"github.com/forIinRanger/subscriptions-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

func main() {
	// ---- logger ----
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// ---- config ----
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("failed to load config", zap.Error(err))
	}
	logger.Info("config loaded", zap.String("db_host", cfg.Database.Host))

	// ---- database ----
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.Database.DSN())
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		logger.Fatal("database ping failed", zap.Error(err))
	}
	logger.Info("database connected")

	// ---- migrations ----
	db, err := goose.OpenDBWithDriver("pgx", cfg.Database.DSN())
	if err != nil {
		logger.Fatal("failed to open db for migrations", zap.Error(err))
	}
	if err := goose.Up(db, "migrations"); err != nil {
		logger.Fatal("migrations failed", zap.Error(err))
	}
	logger.Info("migrations applied")

	// ---- wiring ----
	repo := repository.New(pool)
	svc := service.New(repo, logger)
	h := handler.New(svc, logger)

	// ---- router ----
	router := gin.New()
	router.Use(middleware.Logger(logger), gin.Recovery())

	api := router.Group("/api/v1")
	h.RegisterRoutes(api)

	// Swagger UI
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// ---- server ----
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		logger.Info("server starting", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	// ---- graceful shutdown ----
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}
	logger.Info("server stopped")
}
