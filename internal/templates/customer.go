package templates

import (
	"strings"

	"github.com/khIbrahim/go-print-service/internal/config"
	"github.com/khIbrahim/go-print-service/internal/engine"
	"github.com/khIbrahim/go-print-service/internal/enums"
	"github.com/khIbrahim/go-print-service/internal/models"
)

type CustomerTemplate struct {
	BaseTemplate
}

func NewCustomerTemplate(width int) *CustomerTemplate {
	return &CustomerTemplate{NewBaseTemplate(width)}
}

func (t *CustomerTemplate) GetType() enums.PrintType {
	return enums.PrintTypeCustomer
}

func (t *CustomerTemplate) Render(req *models.PrintRequest) ([]byte, error) {
	builder := t.GetBuilder()

	t.renderMinimalHeader(builder, req)
	t.renderOrderSummary(builder, req)
	t.renderSimpleItems(builder, req.Items)
	t.renderSimpleTotal(builder, req.Pricing)
	t.renderDeliveryInfo(builder, req.Delivery)
	t.renderCustomerFooter(builder, req, config.Cfg.Print.Barcode.Enabled)

	return builder.Build()
}

func (t *CustomerTemplate) renderMinimalHeader(builder *engine.ESCPOSBuilder, req *models.PrintRequest) {
	builder.Bold().Center().Double().
		SimpleLine(strings.ToUpper(req.Store.Name)).
		Normal().EmptyLine()
}

func (t *CustomerTemplate) renderOrderSummary(builder *engine.ESCPOSBuilder, req *models.PrintRequest) {
	builder.Center().
		SimpleLine(FormatOrderNumber(req.OrderNumber))

	if req.Delivery.ContactName != "" {
		builder.SimpleLine("Contact: " + req.Delivery.ContactName)
	}

	builder.SimpleLine(FormatDate(req.CreatedAt)).
		Left().Separator()
}

func (t *CustomerTemplate) renderSimpleItems(builder *engine.ESCPOSBuilder, items []models.ItemInfo) {
	if len(items) == 0 {
		builder.SimpleLine("Aucun article").EmptyLine()
		return
	}

	for _, item := range items {
		builder.ItemLine(item.Name, item.Quantity, CleanPrice(item.UnitPrice))

		for _, opt := range item.Options {
			if !IsPriceZero(opt.Price) {
				builder.ModificationLine(opt.Name, "add", CleanPrice(opt.Price))
			} else {
				builder.SimpleLine(SymbolOption + opt.Name)
			}
		}

		for _, ing := range item.Ingredients {
			if !IsPriceZero(ing.Price) {
				builder.ModificationLine(ing.Name, ing.Action, CleanPrice(ing.Price))
			} else {
				switch ing.Action {
				case "remove", "sup", "-":
					builder.SimpleLine(SymbolRemove + ing.Name)
				case "add", "+":
					builder.SimpleLine(SymbolAdd + ing.Name)
				}
			}
		}
	}

	builder.EmptyLine()
}

func (t *CustomerTemplate) renderSimpleTotal(builder *engine.ESCPOSBuilder, pricing models.PricingInfo) {
	builder.Separator()

	if !IsPriceZero(pricing.DeliveryFee) {
		builder.TotalLine("Livraison", CleanPrice(pricing.DeliveryFee))
		builder.Separator()
	}

	builder.Bold().Center().
		SimpleLine("TOTAL: " + CleanPrice(pricing.Total)).
		Normal().Left()
}

func (t *CustomerTemplate) renderDeliveryInfo(builder *engine.ESCPOSBuilder, delivery models.DeliveryInfo) {
	if delivery.Address == "" {
		return
	}

	builder.Separator().
		SimpleLine("Livraison à:").
		SimpleLine(delivery.Address)

	if delivery.ContactPhone != "" {
		builder.SimpleLine("Tél: " + delivery.ContactPhone)
	}

	if delivery.Notes != "" {
		builder.SimpleLine("Notes: " + delivery.Notes)
	}
}

func (t *CustomerTemplate) renderCustomerFooter(builder *engine.ESCPOSBuilder, req *models.PrintRequest, barcodeEnabled bool) {
	builder.EmptyLine().
		Separator()

	if barcodeEnabled {
		builder.EmptyLine().Barcode(req.OrderNumber)
	}

	builder.EmptyLine().
		Center().
		Bold().
		SimpleLine("Merci pour votre commande!").
		Normal().
		SimpleLine("A bientôt")

	builder.EmptyLine().EmptyLine().Cut()
}
