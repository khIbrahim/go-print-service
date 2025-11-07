package queue

import (
	"context"
	"log"
)

func (q *Queue) runWorker(ctx context.Context, workerID int) {
	defer q.wg.Done()

	log.Printf("[WORKER %d] Démarrage du worker...", workerID)

	for {
		select {
		case <-ctx.Done():
			log.Printf("[WORKER %d] Arrêt du worker...", workerID)
			return
		case job, ok := <-q.channel:
			if !ok {
				log.Printf("[WORKER %d] Canal de traitement fermé, arrêt du worker...", workerID)
				return
			}

			log.Printf("[WORKER %d] Nouveau print job reçu: %s", workerID, job.ID)

			q.processJob(workerID, job)
		}
	}
}
