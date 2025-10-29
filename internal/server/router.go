package server

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type HealthDeps struct {
	Env       string
	DBPing    func(ctx context.Context) error
	RedisPing func(ctx context.Context) error
}

func NewRouter(deps HealthDeps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/healthz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 1*time.Second)
		defer cancel()
		status := gin.H{"status": "ok", "env": deps.Env}
		if deps.DBPing != nil {
			if err := deps.DBPing(ctx); err != nil {
				status["db"] = "down"
			} else {
				status["db"] = "up"
			}
		}
		if deps.RedisPing != nil {
			if err := deps.RedisPing(ctx); err != nil {
				status["redis"] = "down"
			} else {
				status["redis"] = "up"
			}
		}
		c.JSON(http.StatusOK, status)
	})

	return r
}