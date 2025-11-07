package queue

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/khIbrahim/go-print-service/internal/config"
	"github.com/khIbrahim/go-print-service/internal/enums"
	"github.com/khIbrahim/go-print-service/internal/models"
	_ "github.com/mattn/go-sqlite3"
)

type JobStore struct {
	db    *sql.DB
	cache map[string]*models.PrintJob
	mu    sync.RWMutex
}

func NewJobStore(cfg *config.Config) (*JobStore, error) {
	slog.Info("Connexion à la base de données sqlite", "filepath", cfg.Database.FilePath)

	db, err := sql.Open("sqlite3", cfg.Database.FilePath)
	if err != nil {
		slog.Error("Erreur lors de l'ouverture de la base de données sqlite", "error", err)
		return nil, fmt.Errorf("une erreur s'est produite lors de l'ouverture de la base de données : %w", err)
	}

	if err := db.Ping(); err != nil {
		slog.Error("Erreur lors du ping de la base de données sqlite", "error", err)
		return nil, fmt.Errorf("une erreur s'est produite lors du ping de la base de données : %w", err)
	}

	slog.Info("Connexion à la base de données établie avec succès")

	store := &JobStore{
		db:    db,
		cache: make(map[string]*models.PrintJob),
		mu:    sync.RWMutex{},
	}

	if err := store.initialize(cfg); err != nil {
		slog.Error("Erreur lors de l'initialisation de la base de données sqlite", "error", err)
		return nil, fmt.Errorf("une erreur s'est produite lors de l'initialisation de la base de données : %w", err)
	}

	slog.Info("Base de données initialisée & configurée avec succès")

	return store, nil
}

func (store *JobStore) initialize(cfg *config.Config) error {
	store.db.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	store.db.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	store.db.SetConnMaxLifetime(time.Hour * cfg.Database.ConnMaxLifetimeHours)

	if err := store.initSchema(); err != nil {
		return err
	}

	return nil
}

func (store *JobStore) initSchema() error {
	schema := `
		CREATE TABLE IF NOT EXISTS print_jobs(
			id 			 TEXT PRIMARY KEY,
			order_number TEXT NOT NULL,
			type 		 TEXT NOT NULL,
			status 		 TEXT NOT NULL DEFAULT 'pending',
			raw_data 	 BLOB NOT NULL,
			printer      TEXT NOT NULL,
			escpos_data  BLOB,
			attempts     INT DEFAULT 0,
			max_retries  INT DEFAULT 0,
			error        TEXT,
			created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
			processed_at DATETIME
		);

		CREATE INDEX IF NOT EXISTS idx_status ON print_jobs(status);
		CREATE INDEX IF NOT EXISTS idx_created_at ON print_jobs(created_at);
		CREATE INDEX IF NOT EXISTS idx_order_number ON print_jobs(order_number);
`

	_, err := store.db.Exec(schema)

	if err == nil {
		slog.Info("La table `print_jobs` a bien été initialisée.")
	}

	return err
}

func (store *JobStore) Create(job *models.PrintJob) error {
	if job.ID == "" {
		job.ID = uuid.New().String()
	}

	if job.Status == "" {
		job.Status = enums.JobStatusPending
	}

	now := time.Now()
	if job.CreatedAt.IsZero() {
		job.CreatedAt = now
	}
	job.UpdatedAt = now

	if job.MaxRetries == 0 {
		job.MaxRetries = 3
	}

	query := `
		INSERT INTO print_jobs (id, order_number, type, status, printer, raw_data, escpos_data, attempts, max_retries, error, created_at, updated_at, processed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
`
	_, err := store.db.Exec(query,
		job.ID,
		job.OrderNumber,
		string(job.Type),
		string(job.Status),
		job.Printer,
		job.RawData,
		job.ESCPOSData,
		job.Attempts,
		job.MaxRetries,
		job.Error,
		job.CreatedAt,
		job.UpdatedAt,
		job.ProcessedAt,
	)
	if err != nil {
		slog.Error("Erreur lors de l'insertion du print job dans la base de données", "error", err)
		return fmt.Errorf("erreur lors de l'insertion du print job dans la base de données : %w", err)
	}

	store.mu.Lock()
	store.cache[job.ID] = job
	store.mu.Unlock()

	return nil
}

func (store *JobStore) List(filters map[string]interface{}) ([]*models.PrintJob, error) {
	query := `
		SELECT id, order_number, type, status, printer, raw_data, escpos_data, attempts, max_retries, error, created_at, updated_at, processed_at
		FROM print_jobs
		WHERE 1=1
`

	var args []interface{}
	if statuses, ok := filters["status"].([]string); ok && len(statuses) > 0 {
		for i, status := range statuses {
			if i == 0 {
				query += " AND status = ?"
			} else {
				query += " OR status = ?"
			}

			args = append(args, status)
		}
	}

	if orderNumber, ok := filters["order_number"].(string); ok && orderNumber != "" {
		query += " AND ORDER_NUMBER = ?"
		args = append(args, orderNumber)
	}

	query += " ORDER BY created_at DESC"

	if limit, ok := filters["limit"].(int); ok && limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := store.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("[BDD LIST] erreur lors de la récupération des print jobs : %w", err)
	}
	defer rows.Close()

	var jobs []*models.PrintJob
	for rows.Next() {
		var job models.PrintJob
		var rawDataJSON []byte
		var processedAt sql.NullTime

		err := rows.Scan(
			&job.ID,
			&job.OrderNumber,
			&job.Type,
			&job.Status,
			&job.Printer,
			&rawDataJSON,
			&job.ESCPOSData,
			&job.Attempts,
			&job.MaxRetries,
			&job.Error,
			&job.CreatedAt,
			&job.UpdatedAt,
			&processedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("[BDD LIST] erreur lors du scan du print job : %w", err)
		}

		if err := json.Unmarshal(rawDataJSON, &job.RawData); err != nil {
			return nil, fmt.Errorf("[BDD LIST] erreur lors de la conversion des données brutes depuis les bytes : %w", err)
		}

		if processedAt.Valid {
			job.ProcessedAt = processedAt.Time
		}

		jobs = append(jobs, &job)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[BDD LIST] erreur lors de l'itération des print jobs : %w", err)
	}

	return jobs, nil
}

func (store *JobStore) Update(job *models.PrintJob) error {
	query := `
		UPDATE print_jobs
		SET order_number = ?,
		    type 		 = ?,
		    status 		 = ?,
		    printer      = ?,
		    raw_data 	 = ?,
		    escpos_data  = ?,
		    attempts     = ?,
		    max_retries  = ?,
		    error        = ?,
		    updated_at   = ?,
		    processed_at = ?
		WHERE id = ?;
`

	now := time.Now()
	job.UpdatedAt = now

	rawDataJSON, err := json.Marshal(job.RawData)
	if err != nil {
		return fmt.Errorf("[BDD UPDATE] erreur lors de la conversion des données brutes en bytes : %w", err)
	}

	affectedRows, err := store.db.Exec(query,
		job.OrderNumber,
		string(job.Type),
		string(job.Status),
		job.Printer,
		rawDataJSON,
		job.ESCPOSData,
		job.Attempts,
		job.MaxRetries,
		job.Error,
		job.UpdatedAt,
		job.ProcessedAt,
		job.ID,
	)

	if err != nil {
		return fmt.Errorf("[BDD UPDATE] erreur lors de la mise à jour du print job dans la base de données : %w", err)
	}

	if count, _ := affectedRows.RowsAffected(); count == 0 {
		return fmt.Errorf("[BDD UPDATE] aucune ligne n'a été mise à jour pour le print job %s", job.ID)
	}

	store.mu.Lock()
	store.cache[job.ID] = job
	store.mu.Unlock()

	return nil
}

func (store *JobStore) scanJob(rows *sql.Rows) (*models.PrintJob, error) {
	var job models.PrintJob
	var rawDataJSON []byte
	var processedAt sql.NullTime

	err := rows.Scan(
		&job.ID,
		&job.OrderNumber,
		&job.Type,
		&job.Status,
		&job.Printer,
		&rawDataJSON,
		&job.ESCPOSData,
		&job.Attempts,
		&job.MaxRetries,
		&job.Error,
		&job.CreatedAt,
		&job.UpdatedAt,
		&processedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("erreur lors du scan du job : %w", err)
	}

	if err := json.Unmarshal(rawDataJSON, &job.RawData); err != nil {
		return nil, fmt.Errorf("erreur lors de la conversion des données brutes : %w", err)
	}

	if processedAt.Valid {
		job.ProcessedAt = processedAt.Time
	}

	return &job, nil
}

func (store *JobStore) Get(id string) (*models.PrintJob, error) {
	store.mu.RLock()
	if job, exists := store.cache[id]; exists {
		store.mu.RUnlock()
		return job, nil
	}
	store.mu.RUnlock()

	query := `SELECT id, order_number, type, status, printer, raw_data, escpos_data, 
			attempts, max_retries, error, created_at, updated_at, processed_at
		 FROM print_jobs WHERE id = ? LIMIT 1`

	row := store.db.QueryRow(query, id)

	var job models.PrintJob
	var rawDataJSON []byte
	var processedAt sql.NullTime

	err := row.Scan(
		&job.ID,
		&job.OrderNumber,
		&job.Type,
		&job.Status,
		&job.Printer,
		&rawDataJSON,
		&job.ESCPOSData,
		&job.Attempts,
		&job.MaxRetries,
		&job.Error,
		&job.CreatedAt,
		&job.UpdatedAt,
		&processedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("aucun print job trouvé avec l'id %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("erreur lors de la requête : %w", err)
	}

	if err := json.Unmarshal(rawDataJSON, &job.RawData); err != nil {
		return nil, fmt.Errorf("erreur lors de la conversion des données brutes : %w", err)
	}

	if processedAt.Valid {
		job.ProcessedAt = processedAt.Time
	}

	store.mu.Lock()
	store.cache[id] = &job
	store.mu.Unlock()

	return &job, nil
}
