package engine

import "github.com/khIbrahim/go-print-service/internal/config"

const (
	BarcodeTypeUPCA    byte = 65 // 0x41 - UPC-A
	BarcodeTypeUPCE    byte = 66 // 0x42 - UPC-E
	BarcodeTypeEAN13   byte = 67 // 0x43 - EAN13
	BarcodeTypeEAN8    byte = 68 // 0x44 - EAN8
	BarcodeTypeCODE39  byte = 69 // 0x45 - CODE39
	BarcodeTypeITF     byte = 70 // 0x46 - ITF
	BarcodeTypeCODEBAR byte = 71 // 0x47 - CODEBAR
	BarcodeTypeCODE93  byte = 72 // 0x48 - CODE93
	BarcodeTypeCODE128 byte = 73 // 0x49 - CODE128
)

const (
	HRIPositionNone  byte = 0 // Pas de texte
	HRIPositionAbove byte = 1 // Texte au-dessus
	HRIPositionBelow byte = 2 // Texte en dessous
	HRIPositionBoth  byte = 3 // Texte dessus et dessous
)

type BarcodeConfig struct {
	Type        byte
	Height      byte
	Width       byte
	HRIPosition byte
	Font        byte
}

func GetDefaultBarcodeConfig() BarcodeConfig {
	cfg := config.Cfg.Print.Barcode
	return BarcodeConfig{
		Type:        stringToBarcodeType(cfg.Type),
		Height:      byte(cfg.Height),
		Width:       byte(cfg.Width),
		HRIPosition: stringToHRIPosition(cfg.HRIPosition),
		Font:        byte(cfg.Font),
	}
}

func stringToBarcodeType(t string) byte {
	switch t {
	case "upca":
		return BarcodeTypeUPCA
	case "upce":
		return BarcodeTypeUPCE
	case "ean13":
		return BarcodeTypeEAN13
	case "ean8":
		return BarcodeTypeEAN8
	case "code39":
		return BarcodeTypeCODE39
	case "itf":
		return BarcodeTypeITF
	case "codebar":
		return BarcodeTypeCODEBAR
	case "code93":
		return BarcodeTypeCODE93
	case "code128":
		return BarcodeTypeCODE128
	default:
		return BarcodeTypeCODE128
	}
}

func stringToHRIPosition(p string) byte {
	switch p {
	case "above":
		return HRIPositionAbove
	case "below":
		return HRIPositionBelow
	case "both":
		return HRIPositionBoth
	default:
		return HRIPositionNone
	}
}

func GenerateBarcode(data string, config BarcodeConfig) []byte {
	if data == "" {
		return []byte{}
	}

	var buf []byte

	buf = append(buf, EscBarcodeHeight...)
	buf = append(buf, config.Height)

	buf = append(buf, EscBarcodeWidth...)
	buf = append(buf, config.Width)

	buf = append(buf, EscBarcodeHRI...)
	buf = append(buf, config.HRIPosition)

	buf = append(buf, EscBarcodeFont...)
	buf = append(buf, config.Font)

	buf = append(buf, EscBarcodeCmd...)
	buf = append(buf, config.Type)
	buf = append(buf, byte(len(data)))
	buf = append(buf, []byte(data)...)

	return buf
}

func GenerateDefaultBarcode(orderNumber string) []byte {
	return GenerateBarcode(orderNumber, GetDefaultBarcodeConfig())
}

func IsValidForCode128(data string) bool {
	if data == "" {
		return false
	}

	for _, char := range data {
		if char > 127 {
			return false
		}
	}

	return true
}
