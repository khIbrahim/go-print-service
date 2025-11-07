package printer

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/khIbrahim/go-print-service/internal/models"
)

type Storage interface {
	Save(name string, printer *models.Printer) error
	Load(name string) (*models.Printer, error)
	LoadAll() ([]*models.Printer, error)
	Delete(name string) error
}

type JSONStorage struct {
	filePath string
	mu       sync.Mutex
}

func NewJSONStorage(filePath string) *JSONStorage {
	if filePath == "" || !strings.HasSuffix(filePath, ".json") {
		filePath = "printers.json"
	}

	storage := &JSONStorage{filePath, sync.Mutex{}}

	storage.mu.Lock()
	defer storage.mu.Unlock()

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		emptyData := make(map[string]*models.Printer)
		data, _ := json.Marshal(emptyData)

		_ = os.WriteFile(filePath, data, 0644)
	}

	return storage
}

func (storage *JSONStorage) Save(name string, printer *models.Printer) error {
	storage.mu.Lock()
	defer storage.mu.Unlock()

	if err := printer.Validate(); err != nil {
		return fmt.Errorf("l'imprimante %s n'est pas valide: %v", name, err)
	}

	data := make(map[string]*models.Printer)

	if fileData, err := os.ReadFile(storage.filePath); err == nil && len(fileData) > 0 {
		tempData := make(map[string]*models.Printer)

		if err := json.Unmarshal(fileData, &tempData); err != nil {
			backupPath := storage.filePath + ".backup"
			_ = os.WriteFile(backupPath, fileData, 0644)
		} else {
			data = tempData
		}
	}

	data[name] = printer
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("serialization échouée: %v", err)
	}

	tempFile := storage.filePath + ".tmp"
	if err := os.WriteFile(tempFile, jsonData, 0644); err != nil {
		return fmt.Errorf("écriture échouée: %w", err)
	}

	if err := os.Rename(tempFile, storage.filePath); err != nil {
		return fmt.Errorf("rename échoué: %w", err)
	}

	return nil
}

func (storage *JSONStorage) LoadAll() ([]*models.Printer, error) {
	storage.mu.Lock()
	defer storage.mu.Unlock()

	fileData, err := os.ReadFile(storage.filePath)
	if err != nil {
		return nil, fmt.Errorf("lecture échouée: %w", err)
	}

	if len(fileData) == 0 {
		return []*models.Printer{}, nil
	}

	data := make(map[string]*models.Printer)
	if err := json.Unmarshal(fileData, &data); err != nil {
		return nil, fmt.Errorf("parsing échoué: %w", err)
	}

	printers := make([]*models.Printer, 0, len(data))
	for _, printer := range data {
		if err := printer.Validate(); err == nil {
			printers = append(printers, printer)
		}
	}

	return printers, nil
}

func (storage *JSONStorage) Load(name string) (*models.Printer, error) {
	storage.mu.Lock()
	defer storage.mu.Unlock()

	fileData, err := os.ReadFile(storage.filePath)
	if err != nil {
		return nil, fmt.Errorf("lecture échouée: %w", err)
	}

	data := make(map[string]*models.Printer)
	if err := json.Unmarshal(fileData, &data); err != nil {
		return nil, fmt.Errorf("parsing échoué: %w", err)
	}

	printer, exists := data[name]
	if !exists {
		return nil, fmt.Errorf("printer '%s' introuvable", name)
	}

	if err := printer.Validate(); err != nil {
		return nil, fmt.Errorf("printer invalide: %w", err)
	}

	return printer, nil
}

func (storage *JSONStorage) Delete(name string) error {
	storage.mu.Lock()
	defer storage.mu.Unlock()

	fileData, err := os.ReadFile(storage.filePath)
	if err != nil {
		return fmt.Errorf("lecture échouée: %w", err)
	}

	data := make(map[string]*models.Printer)
	if err := json.Unmarshal(fileData, &data); err != nil {
		return fmt.Errorf("parsing échoué: %w", err)
	}

	delete(data, name)

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("serialization échouée: %w", err)
	}

	tempFile := storage.filePath + ".tmp"
	if err := os.WriteFile(tempFile, jsonData, 0644); err != nil {
		return fmt.Errorf("écriture échouée: %w", err)
	}

	return os.Rename(tempFile, storage.filePath)
}
