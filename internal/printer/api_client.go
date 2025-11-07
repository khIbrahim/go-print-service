package printer

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/khIbrahim/go-print-service/internal/models"
)

type APIClientInterface interface {
	FetchPrinter(name string) (*models.Printer, error)
}

type APIClient struct {
	baseURL string
	client  *http.Client
}

func NewAPIClient(baseURL string) *APIClient {
	return &APIClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (api *APIClient) FetchPrinter(name string) (*models.Printer, error) {
	url := fmt.Sprintf("%s/printer/%s", api.baseURL, name)

	resp, err := api.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("requête échouée: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("l'imprimante %s n'existe pas", name)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erreur HTTP: %d", resp.StatusCode)
	}

	var response struct {
		Data *models.Printer `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("erreur décodage : %v", err)
	}

	if response.Data == nil {
		return nil, fmt.Errorf("requête invalide : data manquant")
	}

	if err := response.Data.Validate(); err != nil {
		return nil, fmt.Errorf("imprimante invalide : %w", err)
	}

	return response.Data, nil
}

func (api *APIClient) FetchPrinters() (map[string]*models.Printer, error) {
	url := fmt.Sprintf("%s/printers", api.baseURL)

	resp, err := api.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("requête échouée: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erreur HTTP %d", resp.StatusCode)
	}

	var response struct {
		Data map[string]*models.Printer `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("décodage échoué: %w", err)
	}

	if response.Data == nil {
		return nil, fmt.Errorf("réponse invalide: data manquant")
	}

	validPrinters := make(map[string]*models.Printer)
	for name, printer := range response.Data {
		if err := printer.Validate(); err == nil {
			validPrinters[name] = printer
		}
	}

	return validPrinters, nil
}
