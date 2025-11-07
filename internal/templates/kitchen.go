package templates

import (
	"fmt"

	"github.com/khIbrahim/go-print-service/internal/engine"
	"github.com/khIbrahim/go-print-service/internal/enums"
	"github.com/khIbrahim/go-print-service/internal/models"
)

type KitchenTemplate struct {
	BaseTemplate
}

func NewKitchenTemplate(width int) *KitchenTemplate {
	return &KitchenTemplate{
		BaseTemplate: NewBaseTemplate(width),
	}
}

func (t *KitchenTemplate) GetType() enums.PrintType {
	return enums.PrintTypeKitchen
}

func (t *KitchenTemplate) Render(req *models.PrintRequest) ([]byte, error) {
	builder := t.GetBuilder()

	t.renderKitchenHeader(builder, req)
	t.renderKitchenItems(builder, req.Items)
	t.renderKitchenNotes(builder, req.Notes)
	t.renderKitchenFooter(builder)

	return builder.Build()
}

func (t *KitchenTemplate) renderKitchenHeader(builder *engine.ESCPOSBuilder, req *models.PrintRequest) {
	builder.Bold().Double().Center().
		SimpleLine("=== CUISINE ===").
		Normal().EmptyLine()

	builder.Left().
		Bold().SimpleLine(FormatOrderNumber(req.OrderNumber)).Normal().
		SimpleLine(FormatDate(req.CreatedAt))

	orderType := "SUR PLACE"
	switch req.OrderType {
	case "delivery":
		orderType = "LIVRAISON"
	case "takeaway":
		orderType = "A EMPORTER"
	}
	builder.Bold().SimpleLine("Type: " + orderType).Normal()

	if req.Delivery.ContactName != "" {
		builder.SimpleLine("Client: " + req.Delivery.ContactName)
	}

	builder.Separator()
}

func (t *KitchenTemplate) renderKitchenItems(builder *engine.ESCPOSBuilder, items []models.ItemInfo) {
	if len(items) == 0 {
		builder.SimpleLine("Aucun article").EmptyLine()
		return
	}

	for _, item := range items {
		builder.Bold().SimpleLine(fmt.Sprintf("%dx %s", item.Quantity, item.Name)).Normal()

		for _, opt := range item.Options {
			builder.SimpleLine(SymbolAdd + opt.Name)
		}

		for _, ing := range item.Ingredients {
			symbol := SymbolOption
			prefix := ""

			switch ing.Action {
			case "remove", "sup", "-":
				symbol = SymbolRemove
				prefix = "SANS "
			case "add", "+":
				symbol = SymbolAdd
				prefix = "EXTRA "
			}

			if ing.Action == "remove" || ing.Action == "add" {
				builder.Bold().SimpleLine(symbol + prefix + ing.Name).Normal()
			} else {
				builder.SimpleLine(symbol + ing.Name)
			}
		}

		if item.Notes != "" {
			builder.Bold().SimpleLine(SymbolOption + "NOTE: " + item.Notes).Normal()
		}

		builder.EmptyLine()
	}
}

func (t *KitchenTemplate) renderKitchenNotes(builder *engine.ESCPOSBuilder, notes string) {
	if notes == "" {
		return
	}

	builder.Separator().
		Bold().SimpleLine("INSTRUCTIONS SPECIALES:").Normal().
		SimpleLine(notes).
		Separator()
}

func (t *KitchenTemplate) renderKitchenFooter(builder *engine.ESCPOSBuilder) {
	builder.EmptyLine().
		Center().
		SimpleLine("--- Bon service ---").
		EmptyLine().EmptyLine().
		Cut()
}
