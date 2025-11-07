package printer

import (
	"fmt"
	"log"
	"log/slog"
	"net"
	"sync"
	"time"

	"github.com/khIbrahim/go-print-service/internal/config"
	"github.com/khIbrahim/go-print-service/internal/models"
	"github.com/khIbrahim/go-print-service/internal/renderer"
)

type PrintService struct {
	cache    *Registry
	storage  Storage
	api      *APIClient
	mu       sync.RWMutex
	renderer *renderer.Renderer
}

func NewPrintService(cfg *config.Config) *PrintService {
	service := &PrintService{
		cache:    NewRegistry(),
		storage:  NewJSONStorage("printers.json"),
		api:      NewAPIClient(cfg.Laravel.BaseURL),
		mu:       sync.RWMutex{},
		renderer: renderer.NewRenderer(cfg.Print.Width),
	}

	if err := service.loadFromStorage(); err != nil {
		log.Printf("Chargement storage échoué: %v", err)
	}

	go func() {
		if err := service.syncWithAPI(); err != nil {
			log.Printf("Sync API échouée: %v (mode offline)", err)
		}
	}()

	return service
}

func (s *PrintService) loadFromStorage() error {
	printers, err := s.storage.LoadAll()
	if err != nil {
		return fmt.Errorf("lecture storage échouée: %w", err)
	}

	for _, printer := range printers {
		s.cache.Register(printer.Name, printer)
	}

	log.Printf("%d printers chargés depuis le storage", len(printers))
	return nil
}

func (s *PrintService) syncWithAPI() error {
	printers, err := s.api.FetchPrinters()
	if err != nil {
		return fmt.Errorf("fetch API échoué: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for name, printer := range printers {
		s.cache.Register(name, printer)

		go func(n string, p *models.Printer) {
			if err := s.storage.Save(n, p); err != nil {
				log.Printf("Sauvegarde printer '%s' échouée: %v", n, err)
			}
		}(name, printer)
	}

	log.Printf("%d printers synchronisés depuis l'API", len(printers))
	return nil
}

func (s *PrintService) GetPrinter(name string) (*models.Printer, error) {
	if printer, err := s.cache.Get(name); err == nil {
		return printer, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if printer, err := s.cache.Get(name); err == nil {
		return printer, nil
	}

	if printer, err := s.storage.Load(name); err == nil {
		s.cache.Register(name, printer)
		log.Printf("Printer '%s' chargé depuis le storage", name)
		return printer, nil
	}

	printer, err := s.api.FetchPrinter(name)
	if err != nil {
		return nil, fmt.Errorf("printer '%s' introuvable: %w", name, err)
	}

	s.cache.Register(name, printer)

	go func(n string, p *models.Printer) {
		if err := s.storage.Save(n, p); err != nil {
			log.Printf("Sauvegarde printer '%s' échouée: %v", n, err)
		} else {
			log.Printf("Printer '%s' sauvegardé dans le storage", n)
		}
	}(name, printer)

	log.Printf("Printer '%s' chargé depuis l'API", name)
	return printer, nil
}

func (s *PrintService) ListPrinters() []*models.Printer {
	return s.cache.GetAll()
}

func (s *PrintService) Print(printerName string, data []byte) error {
	printer, err := s.GetPrinter(printerName)
	if err != nil {
		return fmt.Errorf("printer inaccessible: %w", err)
	}

	if !printer.IsActive {
		return fmt.Errorf("printer '%s' désactivé", printerName)
	}

	timeout := time.Duration(printer.Timeout) * time.Second
	conn, err := net.DialTimeout("tcp", printer.Address(), timeout)
	if err != nil {
		return fmt.Errorf("connexion échouée (%s): %w", printer.Address(), err)
	}
	defer conn.Close()

	if err := conn.SetWriteDeadline(time.Now().Add(timeout)); err != nil {
		return fmt.Errorf("configuration timeout échouée: %w", err)
	}

	if _, err := conn.Write(data); err != nil {
		return fmt.Errorf("envoi échoué: %w", err)
	}

	log.Printf("Impression envoyée avec succès à '%s' (%d bytes)", printerName, len(data))
	return nil
}

func (s *PrintService) AddPrinter(printer *models.Printer) error {
	if err := printer.Validate(); err != nil {
		return fmt.Errorf("validation échouée: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.cache.Register(printer.Name, printer)

	go func(p *models.Printer) {
		if err := s.storage.Save(p.Name, p); err != nil {
			log.Printf("Sauvegarde échouée: %v", err)
		}
	}(printer)

	log.Printf("Printer '%s' ajouté", printer.Name)
	return nil
}

func (s *PrintService) DeletePrinter(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.cache.Delete(name)

	go func(n string) {
		if err := s.storage.Delete(n); err != nil {
			log.Printf("Suppression storage échouée: %v", err)
		}
	}(name)

	log.Printf("Printer '%s' supprimé", name)
	return nil
}

func (s *PrintService) RenderJob(job *models.PrintJob) ([]byte, error) {
	return s.renderer.Render(job)
}

func (s *PrintService) IsPrinterAvailable(name string) bool {
	printer, err := s.GetPrinter(name)
	if err != nil {
		return false
	}

	if !printer.IsActive {
		return false
	}

	timeout := 2 * time.Second
	conn, err := net.DialTimeout("tcp", printer.Address(), timeout)
	if err != nil {
		return false
	}
	defer conn.Close()

	return true
}

func (s *PrintService) SyncFromAPI() (int, error) {
	printers, err := s.api.FetchPrinters()
	if err != nil {
		return 0, fmt.Errorf("fetch API échoué: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for name, printer := range printers {
		s.cache.Register(name, printer)

		go func(n string, p *models.Printer) {
			if err := s.storage.Save(n, p); err != nil {
				log.Printf("Sauvegarde printer '%s' échouée: %v", n, err)
			}
		}(name, printer)
	}

	slog.Info("printers synchronisés depuis l'API", "count", len(printers))
	return len(printers), nil
}

func (s *PrintService) GenerateTestTicket() []byte {
	ticket := []byte{
		0x1B, 0x40,
		0x1B, 0x61, 0x01,
	}

	testText := []byte("=== TEST TICKET ===\n\n")
	ticket = append(ticket, testText...)

	testText = []byte("Print Service Test\n")
	ticket = append(ticket, testText...)

	testText = []byte("Date: " + time.Now().Format("2006-01-02 15:04:05") + "\n\n")
	ticket = append(ticket, testText...)

	testText = []byte("Status: OK\n\n\n")
	ticket = append(ticket, testText...)

	ticket = append(ticket, 0x1D, 0x56, 0x00)

	return ticket
}
