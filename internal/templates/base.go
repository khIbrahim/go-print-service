package templates

import (
	"fmt"
	"strings"
	"time"

	"github.com/khIbrahim/go-print-service/internal/engine"
	"github.com/khIbrahim/go-print-service/internal/enums"
	"github.com/khIbrahim/go-print-service/internal/models"
	"github.com/khIbrahim/go-print-service/internal/utils"
)

type Template interface {
	Render(req *models.PrintRequest) ([]byte, error)

	GetType() enums.PrintType
}

const (
	WidthStandard = 48 // 80mm

	DateFormat = "02/01/2006 15:04"

	SymbolRemove = "  - "
	SymbolAdd    = "  + "
	SymbolOption = "  "
)

type BaseTemplate struct {
	width int
}

func NewBaseTemplate(width int) BaseTemplate {
	if width <= 0 {
		width = WidthStandard
	}
	return BaseTemplate{width: width}
}

func (bt *BaseTemplate) GetBuilder() *engine.ESCPOSBuilder {
	return engine.NewESCPOSBuilder(bt.width)
}

func FormatOrderNumber(orderNumber string) string {
	orderNumber = strings.TrimPrefix(orderNumber, "CMD-")
	orderNumber = strings.TrimPrefix(orderNumber, "ORD-")
	orderNumber = strings.TrimPrefix(orderNumber, "#")
	return fmt.Sprintf("Commande: %s", orderNumber)
}

func FormatDate(t time.Time) string {
	return fmt.Sprintf("Date: %s", t.Format(DateFormat))
}

func IsPriceZero(price string) bool {
	if price == "" {
		return true
	}

	price = strings.TrimSpace(price)
	price = strings.ReplaceAll(price, " ", "")
	price = strings.ReplaceAll(price, ",", ".")

	switch price {
	case "0", "0.0", "0.00", "0DA", "0.00DA":
		return true
	}

	return false
}

func CleanPrice(price string) string {
	return utils.SanitizePrice(price)
}

func FormatContact(name, phone string) string {
	name = strings.TrimSpace(name)
	phone = strings.TrimSpace(phone)

	if name != "" && phone != "" {
		return name + " | " + phone
	}
	if name != "" {
		return name
	}
	if phone != "" {
		return phone
	}
	return ""
}

func (bt *BaseTemplate) RenderOrderBarcode(builder *engine.ESCPOSBuilder, orderNumber string) {
	builder.EmptyLine().
		Barcode(orderNumber).
		EmptyLine().EmptyLine()
}
