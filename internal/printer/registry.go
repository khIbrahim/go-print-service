package printer

import (
	"errors"
	"sync"

	"github.com/khIbrahim/go-print-service/internal/models"
)

type Registry struct {
	printers map[string]*models.Printer
	mu       sync.RWMutex
}

var ErrPrinterNotFound = errors.New("printer non existant")

func NewRegistry() *Registry {
	return &Registry{
		printers: make(map[string]*models.Printer),
		mu:       sync.RWMutex{},
	}
}

func (registry *Registry) Register(name string, printer *models.Printer) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.printers[name] = printer
}

func (registry *Registry) Get(name string) (*models.Printer, error) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()

	printer, exists := registry.printers[name]
	if !exists {
		return nil, ErrPrinterNotFound
	}

	return printer, nil
}

func (registry *Registry) GetAll() []*models.Printer {
	registry.mu.RLock()
	defer registry.mu.RUnlock()

	printers := make([]*models.Printer, 0, len(registry.printers))
	for _, printer := range registry.printers {
		printers = append(printers, printer)
	}

	return printers
}

func (registry *Registry) Delete(name string) {
	registry.mu.Lock()
	defer registry.mu.Unlock()

	delete(registry.printers, name)
}
