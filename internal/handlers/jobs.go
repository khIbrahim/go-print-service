package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/khIbrahim/go-print-service/internal/enums"
	"github.com/khIbrahim/go-print-service/internal/queue"
)

func ListJobs(c *gin.Context, store *queue.JobStore) {
	status := c.Query("status")
	orderNumber := c.Query("order_number")
	limit := c.Query("limit")

	filters := make(map[string]interface{})
	if status != "" {
		filters["status"] = []string{status}
	}

	if orderNumber != "" {
		filters["order_number"] = orderNumber
	}

	if limit != "" {
		limitInt, err := strconv.Atoi(limit)
		if err == nil {
			filters["limit"] = limitInt
		}
	}

	jobs, err := store.List(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   len(jobs),
		"data":    jobs,
	})
}

func GetJob(c *gin.Context, store *queue.JobStore) {
	id := c.Param("id")

	job, err := store.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    job,
	})
}

func GetJobStatus(c *gin.Context, store *queue.JobStore) {
	id := c.Param("id")

	job, err := store.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"job_id":   job.ID,
		"status":   string(job.Status),
		"attempts": job.Attempts,
		"error":    job.Error,
	})
}

func Retry(c *gin.Context, queue *queue.Queue) {
	id := c.Param("id")

	job, err := queue.GetStore().Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	if job.Status != enums.JobStatusDead {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "le job doit avoir le status 'dead'",
		})
		return
	}

	job.Status = enums.JobStatusPending
	job.UpdatedAt = time.Now()
	job.Attempts = 0
	job.Error = ""
	if err := queue.GetStore().Update(job); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if _, err := queue.Enqueue(job, false); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Job remis à la queue",
		"job_id":  job.ID,
	})
}

func GetStatuses(c *gin.Context, q *queue.Queue) {
	stats := make(map[string]int)

	statuses := enums.JobStatusAll()

	for _, status := range statuses {
		jobs, err := q.GetStore().List(map[string]interface{}{
			"status": []string{string(status)},
		})

		if err != nil {
			continue
		}

		stats[string(status)] = len(jobs)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"stats":   stats,
	})
}
