package server

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/khIbrahim/go-print-service/internal/config"
	"github.com/khIbrahim/go-print-service/internal/queue"
)

func New(cfg *config.Config, queue *queue.Queue) (*http.Server, error) {
	router := setupRouter(queue)

	return &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler: router,
	}, nil
}

func setupRouter(queue *queue.Queue) *gin.Engine {
	router := gin.Default()

	setup(router)
	SetupRouter(router, queue)
	SetupJobRoutes(router, queue)
	SetupPrintersRoutes(router, queue.GetService())

	return router
}

func setup(router *gin.Engine) {
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}

		c.Next()
	})
}
