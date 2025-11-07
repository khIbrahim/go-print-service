package logger

import (
	"log/slog"
	"os"
)

var Logger *slog.Logger

func Init() {
	var handler slog.Handler

	handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	Logger = slog.New(handler)
	slog.SetDefault(Logger)
}

func WithWorker(workerID int) *slog.Logger {
	return Logger.With("worker_id", workerID)
}

func WithJob(jobID string) *slog.Logger {
	return Logger.With("job_id", jobID)
}
