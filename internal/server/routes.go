package server

import (
	"github.com/gin-gonic/gin"
	"github.com/khIbrahim/go-print-service/internal/handlers"
	"github.com/khIbrahim/go-print-service/internal/printer"
	"github.com/khIbrahim/go-print-service/internal/queue"
)

func SetupRouter(router *gin.Engine, queue *queue.Queue) {
	handler := handlers.NewHandler(queue)

	router.GET("/health", handlers.Health)
	router.POST("/print", func(c *gin.Context) {
		handlers.Print(c, handler)
	})
}

func SetupJobRoutes(router *gin.Engine, queue *queue.Queue) {
	jobs := router.Group("/jobs")
	{
		jobs.GET("", func(c *gin.Context) {
			handlers.ListJobs(c, queue.GetStore())
		})

		jobs.GET("/:id", func(c *gin.Context) {
			handlers.GetJob(c, queue.GetStore())
		})

		jobs.GET("/:id/status", func(c *gin.Context) {
			handlers.GetJobStatus(c, queue.GetStore())
		})

		jobs.POST("/:id/retry", func(c *gin.Context) {
			handlers.Retry(c, queue)
		})

		jobs.GET("/status", func(c *gin.Context) {
			handlers.GetStatuses(c, queue)
		})
	}
}

func SetupPrintersRoutes(router *gin.Engine, service *printer.PrintService) {
	printers := router.Group("/printers")
	{
		printers.GET("", func(c *gin.Context) {
			handlers.ListPrinters(c, service)
		})
		printers.GET("/:name", func(c *gin.Context) {
			handlers.GetPrinter(c, service)
		})
		printers.GET("/:name/status", func(c *gin.Context) {
			handlers.GetPrinterStatus(c, service)
		})
		printers.POST("/:name/test", func(c *gin.Context) {
			handlers.TestPrinter(c, service)
		})
		printers.POST("/sync", func(c *gin.Context) {
			handlers.SyncPrinters(c, service)
		})
	}
}
