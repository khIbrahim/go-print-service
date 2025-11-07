package renderer

import (
	"encoding/json"
	"fmt"

	"github.com/khIbrahim/go-print-service/internal/enums"
	"github.com/khIbrahim/go-print-service/internal/models"
	"github.com/khIbrahim/go-print-service/internal/templates"
)

type IRenderer interface {
	Render(job *models.PrintJob) ([]byte, error)
}

type Renderer struct {
	templates map[enums.PrintType]templates.Template
	width     int
}

func NewRenderer(width int) *Renderer {
	if width <= 0 {
		width = templates.WidthStandard
	}

	renderer := &Renderer{
		templates: make(map[enums.PrintType]templates.Template),
		width:     width,
	}

	renderer.RegisterTemplate(enums.PrintTypeReceipt, templates.NewReceiptTemplate(width))
	renderer.RegisterTemplate(enums.PrintTypeCustomer, templates.NewCustomerTemplate(width))
	renderer.RegisterTemplate(enums.PrintTypeKitchen, templates.NewKitchenTemplate(width))

	return renderer
}

func (renderer *Renderer) RegisterTemplate(printType enums.PrintType, template templates.Template) {
	renderer.templates[printType] = template
}

func (renderer *Renderer) Render(job *models.PrintJob) ([]byte, error) {
	var request models.PrintRequest
	if err := json.Unmarshal(job.RawData, &request); err != nil {
		return nil, fmt.Errorf("parsing print request échoué: %w", err)
	}

	template, exists := renderer.templates[job.Type]
	if !exists {
		return nil, fmt.Errorf("type de print '%s' non supporté", job.Type)
	}

	return template.Render(&request)
}
