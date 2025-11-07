package engine

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/khIbrahim/go-print-service/internal/utils"
)

type IESCPOSBuilder interface {
	Reset() *ESCPOSBuilder

	Center() *ESCPOSBuilder
	Left() *ESCPOSBuilder
	Right() *ESCPOSBuilder

	Bold() *ESCPOSBuilder
	Normal() *ESCPOSBuilder

	Double() *ESCPOSBuilder
	Text(content string) *ESCPOSBuilder
	Line(char string) *ESCPOSBuilder
	SimpleLine(line string) *ESCPOSBuilder
	Separator() *ESCPOSBuilder
	EmptyLine() *ESCPOSBuilder

	ItemLine(name string, quantity int, price string) *ESCPOSBuilder
	TotalLine(label string, amount string) *ESCPOSBuilder
	ModificationLine(name string, action string, price string) *ESCPOSBuilder

	Write(w []byte) *ESCPOSBuilder
	Cut() *ESCPOSBuilder
	CutFull() *ESCPOSBuilder

	Barcode(data string) *ESCPOSBuilder

	Build() ([]byte, error)
}

type ESCPOSBuilder struct {
	buffer  *bytes.Buffer
	width   int
	hasInit bool
}

func NewESCPOSBuilder(width int) *ESCPOSBuilder {
	if width <= 0 {
		width = 48
	}

	builder := &ESCPOSBuilder{
		buffer:  &bytes.Buffer{},
		width:   width,
		hasInit: false,
	}

	builder.Reset()

	return builder
}

func (builder *ESCPOSBuilder) Reset() *ESCPOSBuilder {
	if !builder.hasInit {
		builder.buffer.Write(GetInitSequence())
		builder.hasInit = true
	} else {
		builder.buffer.Write(EscInit)
	}

	return builder
}

func (builder *ESCPOSBuilder) Center() *ESCPOSBuilder {
	builder.buffer.Write(EscAlignCenter)

	return builder
}

func (builder *ESCPOSBuilder) Left() *ESCPOSBuilder {
	builder.buffer.Write(EscAlignLeft)

	return builder
}

func (builder *ESCPOSBuilder) Right() *ESCPOSBuilder {
	builder.buffer.Write(EscAlignRight)

	return builder
}

func (builder *ESCPOSBuilder) Bold() *ESCPOSBuilder {
	builder.buffer.Write(EscBoldOn)

	return builder
}

func (builder *ESCPOSBuilder) Normal() *ESCPOSBuilder {
	builder.buffer.Write(EscBoldOff)
	builder.buffer.Write(EscDoubleOff)

	return builder
}

func (builder *ESCPOSBuilder) Double() *ESCPOSBuilder {
	builder.buffer.Write(EscDoubleOn)

	return builder
}

func (builder *ESCPOSBuilder) Text(content string) *ESCPOSBuilder {
	encoded, err := utils.EncodeCP1252(content)
	if err != nil {
		builder.buffer.WriteString("[ERREUR ENCODING]")
		return builder
	}

	builder.buffer.Write(encoded)
	return builder
}

func (builder *ESCPOSBuilder) Line(char string) *ESCPOSBuilder {
	if char == "" {
		char = "-"
	}

	charLen := utf8.RuneCountInString(char)
	if charLen == 0 {
		return builder
	}

	repeat := builder.width / charLen
	line := strings.Repeat(char, repeat)

	if utf8.RuneCountInString(line) > builder.width {
		runes := []rune(line)
		line = string(runes[:builder.width])
	}

	return builder.SimpleLine(line)
}

func (builder *ESCPOSBuilder) SimpleLine(line string) *ESCPOSBuilder {
	return builder.Text(line + "\n")
}

func (builder *ESCPOSBuilder) Separator() *ESCPOSBuilder {
	return builder.Line("-")
}

func (builder *ESCPOSBuilder) EmptyLine() *ESCPOSBuilder {
	builder.buffer.WriteByte('\n')

	return builder
}

func (builder *ESCPOSBuilder) ItemLine(name string, quantity int, price string) *ESCPOSBuilder {
	qtyStr := fmt.Sprintf("%dx ", quantity)

	availableWidth := builder.width - len(qtyStr) - utf8.RuneCountInString(price) - 1

	nameRunes := []rune(name)
	if len(nameRunes) > availableWidth {
		if availableWidth > 3 {
			name = string(nameRunes[:availableWidth-3]) + "..."
		} else {
			name = string(nameRunes[:availableWidth])
		}
	}

	line := qtyStr + name
	spacesNeeded := builder.width - utf8.RuneCountInString(line) - utf8.RuneCountInString(price)
	if spacesNeeded < 1 {
		spacesNeeded = 1
	}

	line += strings.Repeat(" ", spacesNeeded) + price

	return builder.SimpleLine(line).Normal().Left()
}

func (builder *ESCPOSBuilder) TotalLine(label string, amount string) *ESCPOSBuilder {
	labelLen := utf8.RuneCountInString(label)
	amountLen := utf8.RuneCountInString(amount)

	spacesNeeded := builder.width - labelLen - amountLen
	if spacesNeeded < 1 {
		spacesNeeded = 1
	}

	line := label + strings.Repeat(" ", spacesNeeded) + amount

	return builder.SimpleLine(line)
}

func (builder *ESCPOSBuilder) ModificationLine(name string, action string, price string) *ESCPOSBuilder {
	prefix := "  "
	if action == "remove" || action == "sup" || action == "-" {
		prefix = "  - "
	} else if action == "add" || action == "+" {
		prefix = "  + "
	}

	text := prefix + name

	if price != "" && price != "0 DA" && price != "0,00 DA" {
		textLen := utf8.RuneCountInString(text)
		priceWithSign := "+" + price
		priceLen := utf8.RuneCountInString(priceWithSign)

		spacesNeeded := builder.width - textLen - priceLen
		if spacesNeeded < 1 {
			spacesNeeded = 1
		}

		text += strings.Repeat(" ", spacesNeeded) + priceWithSign
	}

	return builder.SimpleLine(text)
}

func (builder *ESCPOSBuilder) Write(w []byte) *ESCPOSBuilder {
	builder.buffer.Write(w)

	return builder
}

func (builder *ESCPOSBuilder) Cut() *ESCPOSBuilder {
	builder.buffer.Write(EscCutPartial)

	return builder
}

func (builder *ESCPOSBuilder) CutFull() *ESCPOSBuilder {
	builder.buffer.Write(EscCutFull)

	return builder
}

func (builder *ESCPOSBuilder) Barcode(data string) *ESCPOSBuilder {
	if data == "" {
		return builder
	}

	if !IsValidForCode128(data) {
		return builder.SimpleLine("Barcode Invalide " + data)
	}

	builder.buffer.Write(EscAlignCenter)

	barcode := GenerateDefaultBarcode(data)
	builder.buffer.Write(barcode)

	builder.buffer.WriteByte('\n')
	builder.buffer.Write(EscAlignLeft)

	return builder
}

func (builder *ESCPOSBuilder) Build() ([]byte, error) {
	if builder.buffer.Len() == 0 {
		return nil, fmt.Errorf("buffer vide: aucune donnée à imprimer")
	}

	data := make([]byte, builder.buffer.Len())
	copy(data, builder.buffer.Bytes())

	return data, nil
}
