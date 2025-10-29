package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zhenghowy/arbisync-backend/internal/config"
	"github.com/zhenghowy/arbisync-backend/internal/db"
	"github.com/zhenghowy/arbisync-backend/internal/logging"
	"github.com/zhenghowy/arbisync-backend/internal/redis"
	"github.com/zhenghowy/arbisync-backend/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger := logging.New(cfg.Log)
	logger.Info("config loaded", "env", cfg.Env)

	switch cfg.Env {
	case "prod":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}

	// optional DB
	var sqlDBClose func()
	var dbPing func(ctx context.Context) error
	if cfg.DB.Enabled {
		if dbConn, err := db.Open(cfg.DB); err != nil {
			logger.Error("db connect failed", "error", err)
		} else {
			logger.Info("db connected")
			sqlDBClose = func() { _ = dbConn.Close() }
			dbPing = func(ctx context.Context) error { return dbConn.PingContext(ctx) }
		}
	}

	// optional Redis
	var redisClose func()
	var redisPing func(ctx context.Context) error
	if cfg.Redis.Enabled {
-		if rc, err := redisx.Open(cfg.Redis); err != nil {
+		if rc, err := redis.Open(cfg.Redis); err != nil {
			logger.Error("redis connect failed", "error", err)
		} else if rc != nil {
			logger.Info("redis connected")
			redisClose = func() { _ = rc.Close() }
			redisPing = func(ctx context.Context) error { return rc.Ping(ctx).Err() }
		}
	}

	port := cfg.Server.Port
	if port == "" {
		port = "8080"
	}

	r := server.NewRouter(server.HealthDeps{Env: cfg.Env, DBPing: dbPing, RedisPing: redisPing})

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		logger.Info("server listening", "env", cfg.Env, "url", "http://localhost:"+port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("listen error", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutdown signal received")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server shutdown", "error", err)
	}
	if sqlDBClose != nil { sqlDBClose() }
	if redisClose != nil { redisClose() }
	logger.Info("server exiting")
}