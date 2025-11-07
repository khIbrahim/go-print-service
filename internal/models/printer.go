package models

import "fmt"

type Printer struct {
	Name     string `json:"name"`
	IP       string `json:"ip"`
	Port     int    `json:"port"`
	IsActive bool   `json:"is_active"`
	Timeout  int    `json:"timeout"`
	MaxWidth int    `json:"max_width"`
}

func (printer *Printer) Validate() error {
	if printer.Name == "" {
		return fmt.Errorf("le nom de l'imprimante est requis")
	}

	if printer.IP == "" {
		return fmt.Errorf("l'adresse IP de l'imprimante est requise")
	}

	if printer.Port <= 0 || printer.Port > 65535 {
		return fmt.Errorf("le port de l'imprimante doit être compris entre 1 et 65535")
	}

	if printer.Timeout <= 0 {
		printer.Timeout = 5
	}

	if printer.MaxWidth <= 0 {
		printer.MaxWidth = 48
	}

	return nil
}

func (printer *Printer) Address() string {
	return fmt.Sprintf("%s:%d", printer.IP, printer.Port)
}
