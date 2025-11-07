package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/khIbrahim/go-print-service/internal/enums"
	"github.com/khIbrahim/go-print-service/internal/models"
	"github.com/khIbrahim/go-print-service/internal/queue"
)

type Handler struct {
	queue *queue.Queue
}

func NewHandler(q *queue.Queue) *Handler {
	return &Handler{
		queue: q,
	}
}

func Print(c *gin.Context, h *Handler) {
	var req models.PrintRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Données de requête invalides",
			"error":   err.Error(),
		})
		return
	}

	rawData, err := req.ToRawData()
	if err != nil {
		c.JSON(500, gin.H{
			"message": "Échec de la conversion des données de la requête en données brutes",
			"error":   err.Error(),
		})
		return
	}

	jobIDs := make(map[string]string)
	for printType, printerName := range req.Printings {
		job := &models.PrintJob{
			OrderNumber: req.OrderNumber,
			Type:        enums.PrintType(printType),
			Printer:     printerName,
			RawData:     rawData,
		}

		jobID, err := h.queue.Enqueue(job, true)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		jobIDs[printType] = jobID
	}

	c.JSON(202, gin.H{
		"message": "Jobs créés et envoyé aux workers",
		"jobs":    jobIDs,
	})
}
