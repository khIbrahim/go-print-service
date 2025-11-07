package queue

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"sync"
	"time"

	"github.com/khIbrahim/go-print-service/internal/enums"
	"github.com/khIbrahim/go-print-service/internal/logger"
	"github.com/khIbrahim/go-print-service/internal/models"
	"github.com/khIbrahim/go-print-service/internal/printer"
)

type Queue struct {
	store        *JobStore
	channel      chan *models.PrintJob
	printService *printer.PrintService
	workers      int
	wg           sync.WaitGroup
}

func NewQueue(store *JobStore, printService *printer.PrintService, workers int) *Queue {
	return &Queue{
		store:        store,
		channel:      make(chan *models.PrintJob, 100),
		printService: printService,
		workers:      workers,
	}
}

func (q *Queue) GetStore() *JobStore {
	return q.store
}

func (q *Queue) Enqueue(job *models.PrintJob, persist bool) (string, error) {
	if job.OrderNumber == "" {
		return "", fmt.Errorf("order_number requis")
	}
	if job.Type == "" {
		return "", fmt.Errorf("type requis")
	}
	if job.Printer == "" {
		return "", fmt.Errorf("printer requis")
	}

	if job.MaxRetries == 0 {
		job.MaxRetries = 3
	}

	job.Status = enums.JobStatusPending

	if persist {
		if err := q.store.Create(job); err != nil {
			slog.Error("job creation échouée",
				"job_id", job.ID,
				"error", err,
			)
			return "", fmt.Errorf("échec de la création du print job dans la base de données : %w", err)
		}
	}

	slog.Info("job enqueued",
		"job_id", job.ID,
		"order_number", job.OrderNumber,
		"type", job.Type,
		"printer", job.Printer,
	)

	select {
	case q.channel <- job:
		slog.Debug("job envoyé au channel", "job_id", job.ID)
	default:
		slog.Warn("channel full job retardé", "job_id", job.ID)
	}

	return job.ID, nil
}

func (q *Queue) recoverPendingJobs() error {
	jobs, err := q.store.List(map[string]interface{}{
		"status": []string{
			string(enums.JobStatusPending),
			string(enums.JobStatusProcessing),
		},
	})

	if err != nil {
		return fmt.Errorf("échec de la récupération des print jobs en attente : %w", err)
	}

	if len(jobs) == 0 {
		log.Printf("[QUEUE] Aucun print job en attente à récupérer.")
		return nil
	}

	log.Printf("[QUEUE] Récupération de %d print jobs en attente...", len(jobs))

	for _, job := range jobs {
		if job.Status == enums.JobStatusProcessing {
			job.Status = enums.JobStatusPending
			if err := q.store.Update(job); err != nil {
				log.Printf("[QUEUE] Échec de la mise à jour du statut du print job %s : %v", job.ID, err)
				continue
			}
		}

		select {
		case q.channel <- job:
			log.Printf("[QUEUE] Print job %s récupéré et envoyé au canal de traitement", job.ID)
		default:
			log.Printf("[QUEUE] Canal de traitement plein, le print job %s sera traité ultérieurement", job.ID)
		}
	}

	return nil
}

func (q *Queue) Start(ctx context.Context) {
	log.Printf("[QUEUE] Démarrage de la file d'attente avec %d workers...", q.workers)

	if err := q.recoverPendingJobs(); err != nil {
		log.Printf("[QUEUE] Erreur lors de la récupération des print jobs en attente : %v", err)
	}

	for i := 0; i < q.workers; i++ {
		q.wg.Add(1)
		go q.runWorker(ctx, i)
	}

	log.Printf("[QUEUE] File d'attente démarrée avec succès.")
}

func (q *Queue) processJob(workerID int, job *models.PrintJob) {
	workerLog := logger.WithWorker(workerID).With("job_id", job.ID)

	workerLog.Info("job processing started",
		"order_number", job.OrderNumber,
		"attempt", job.Attempts,
	)

	job.Status = enums.JobStatusProcessing
	job.Attempts++
	job.UpdatedAt = time.Now()

	printData, err := q.printService.RenderJob(job)
	if err != nil {
		q.handleJobError(workerID, job, err)
		return
	}
	job.ESCPOSData = printData

	if err := q.store.Update(job); err != nil {
		workerLog.Error("update du job status en processing échoué", "error", err)
		q.handleJobError(workerID, job, err)
		return
	}

	if err := q.printService.Print(job.Printer, printData); err != nil {
		q.handleJobError(workerID, job, err)
		return
	}

	job.Status = enums.JobStatusCompleted
	job.UpdatedAt = time.Now()
	job.ProcessedAt = time.Now()
	job.Error = ""

	if err := q.store.Update(job); err != nil {
		workerLog.Error("update du job status en completed échoué", "error", err)
		q.handleJobError(workerID, job, err)
		return
	}

	workerLog.Info("job processing terminé avec succès", "order_number", job.OrderNumber, "id", job.ID)
}

func (q *Queue) handleJobError(workerID int, job *models.PrintJob, err error) {
	workerLog := logger.WithWorker(workerID).With("job_id", job.ID)
	workerLog.Error("erreur lors du traitement du job",
		"error", err,
		"attempt", job.Attempts,
		"max_retries", job.MaxRetries,
	)

	job.UpdatedAt = time.Now()
	job.Error = err.Error()

	if job.Attempts >= job.MaxRetries {
		job.Status = enums.JobStatusDead

		if err := q.store.Update(job); err != nil {
			workerLog.Error("update du job status en dead échoué",
				"error", err,
				"job_id", job.ID,
				"attempts", job.Attempts,
				"max_retries", job.MaxRetries,
			)
			return
		}

		workerLog.Info("job marked as dead after max retries",
			"attempts", job.Attempts,
			"max_retries", job.MaxRetries,
		)
		return
	}

	if err := q.store.Update(job); err != nil {
		workerLog.Error("update du job status échoué",
			"error", err,
			"job_id", job.ID,
			"attempts", job.Attempts,
			"max_retries", job.MaxRetries,
		)
		return
	}

	backoff := time.Duration(1<<uint(job.Attempts)) * time.Second
	if backoff > 60*time.Second {
		backoff = 60 * time.Second
	}

	workerLog.Info("waiting before retrying job", "backoff", backoff, "attempt", job.Attempts, "max_retries", job.MaxRetries, "error", err)

	time.Sleep(backoff)

	job.Status = enums.JobStatusPending

	if err := q.store.Update(job); err != nil {
		workerLog.Error("update du job status en pending échoué",
			"error", err,
			"job_id", job.ID,
			"attempts", job.Attempts,
			"max_retries", job.MaxRetries,
		)
		return
	}

	select {
	case q.channel <- job:
		workerLog.Debug("job re-enqueued pour le retry", "attempt", job.Attempts, "max_retries", job.MaxRetries)
	default:
		workerLog.Warn("channel full job retry delayed", "attempt", job.Attempts, "max_retries", job.MaxRetries)
	}
}

func (q *Queue) Wait() {
	q.wg.Wait()

	log.Printf("[QUEUE] Tous les workers se sont arrêtés.")
}

func (q *Queue) GetService() *printer.PrintService {
	return q.printService
}
