package templates

import (
	"strings"

	"github.com/khIbrahim/go-print-service/internal/config"
	"github.com/khIbrahim/go-print-service/internal/engine"
	"github.com/khIbrahim/go-print-service/internal/enums"
	"github.com/khIbrahim/go-print-service/internal/models"
)

type ReceiptTemplate struct {
	BaseTemplate
}

func NewReceiptTemplate(width int) *ReceiptTemplate {
	return &ReceiptTemplate{
		BaseTemplate: NewBaseTemplate(width),
	}
}

func (t *ReceiptTemplate) GetType() enums.PrintType {
	return enums.PrintTypeReceipt
}

func (t *ReceiptTemplate) Render(req *models.PrintRequest) ([]byte, error) {
	builder := t.GetBuilder()

	t.renderLegalHeader(builder, req)
	t.renderReceiptInfo(builder, req)
	t.renderDetailedItems(builder, req.Items)
	t.renderSpecialNotes(builder, req.Notes)
	t.renderDetailedPricing(builder, req.Pricing)
	t.renderDeliveryInfo(builder, req.Delivery)

	if config.Cfg.Print.Barcode.Enabled {
		t.renderBarcode(builder, req.OrderNumber)
	}

	t.renderLegalFooter(builder, req.Store)

	return builder.Build()
}

func (t *ReceiptTemplate) renderLegalHeader(builder *engine.ESCPOSBuilder, req *models.PrintRequest) {
	builder.Bold().Center().Double().
		SimpleLine(strings.ToUpper(req.Store.Name)).
		Normal().
		SimpleLine(req.Store.Address)

	if req.Store.Phone != "" {
		builder.SimpleLine("Tel: " + req.Store.Phone)
	}

	builder.EmptyLine()
}

func (t *ReceiptTemplate) renderReceiptInfo(builder *engine.ESCPOSBuilder, req *models.PrintRequest) {
	builder.Left().
		SimpleLine(FormatOrderNumber(req.OrderNumber)).
		SimpleLine(FormatDate(req.CreatedAt))

	orderType := "Sur place"
	switch req.OrderType {
	case "delivery":
		orderType = "Livraison"
	case "takeaway":
		orderType = "A emporter"
	}
	builder.SimpleLine("Type: " + orderType)

	if req.Creator != "" {
		builder.SimpleLine("Caissier: " + req.Creator)
	}
	if req.PaymentMethod != "" {
		builder.SimpleLine("Paiement: " + req.PaymentMethod)
	}

	builder.Separator()
}

func (t *ReceiptTemplate) renderDetailedItems(builder *engine.ESCPOSBuilder, items []models.ItemInfo) {
	if len(items) == 0 {
		builder.SimpleLine("Aucun article").EmptyLine()
		return
	}

	for _, item := range items {
		builder.ItemLine(item.Name, item.Quantity, CleanPrice(item.UnitPrice))

		for _, opt := range item.Options {
			if !IsPriceZero(opt.Price) {
				builder.ModificationLine(opt.Name, "", CleanPrice(opt.Price))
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
				default:
					builder.SimpleLine(SymbolOption + ing.Name)
				}
			}
		}

		if item.Notes != "" {
			builder.SimpleLine(SymbolOption + item.Notes)
		}

		builder.EmptyLine()
	}
}

func (t *ReceiptTemplate) renderSpecialNotes(builder *engine.ESCPOSBuilder, notes string) {
	if notes == "" {
		return
	}

	builder.SimpleLine("Instructions speciales:").
		SimpleLine(notes).
		EmptyLine()
}

func (t *ReceiptTemplate) renderDetailedPricing(builder *engine.ESCPOSBuilder, pricing models.PricingInfo) {
	builder.Separator()

	builder.TotalLine("Sous-total", CleanPrice(pricing.Subtotal))

	if !IsPriceZero(pricing.Discount) {
		builder.TotalLine("Remise", "-"+CleanPrice(pricing.Discount))
	}

	if !IsPriceZero(pricing.Tax) {
		builder.TotalLine("TVA incluse", CleanPrice(pricing.Tax))
	}

	if !IsPriceZero(pricing.DeliveryFee) {
		builder.TotalLine("Livraison", CleanPrice(pricing.DeliveryFee))
	}

	builder.Separator().
		Bold().TotalLine("TOTAL TTC", CleanPrice(pricing.Total)).Normal()

	// TODO: TVA
	// if !IsPriceZero(pricing.Tax) {
	//     builder.EmptyLine().SimpleLine("Dont TVA: " + CleanPrice(pricing.Tax))
	// }
}

func (t *ReceiptTemplate) renderDeliveryInfo(builder *engine.ESCPOSBuilder, delivery models.DeliveryInfo) {
	if delivery.Address == "" {
		return
	}

	builder.Separator().
		SimpleLine("Livraison a:")

	builder.SimpleLine(delivery.Address)

	if contact := FormatContact(delivery.ContactName, delivery.ContactPhone); contact != "" {
		builder.SimpleLine(contact)
	}

	if delivery.Notes != "" {
		builder.SimpleLine("Notes: " + delivery.Notes)
	}
}

func (t *ReceiptTemplate) renderBarcode(builder *engine.ESCPOSBuilder, orderNumber string) {
	builder.Separator().
		Center().
		Barcode(orderNumber).
		Left()
}

func (t *ReceiptTemplate) renderLegalFooter(b *engine.ESCPOSBuilder, store models.StoreInfo) {
	b.Separator().
		Center().
		SimpleLine("Merci pour votre visite").
		EmptyLine()

	if store.Phone != "" {
		b.SimpleLine("Service client: " + store.Phone)
	}

	b.EmptyLine().
		SimpleLine("Document à conserver").
		SimpleLine("échange/remboursement: 14 jours")

	b.EmptyLine().EmptyLine().Cut()
}
