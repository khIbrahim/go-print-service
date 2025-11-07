package utils

import (
	"strings"
	"sync"
	"unicode"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

var encoderPool = sync.Pool{
	New: func() interface{} {
		return charmap.Windows1252.NewEncoder()
	},
}

func EncodeCP1252(text string) ([]byte, error) {
	if text == "" {
		return []byte{}, nil
	}

	encoder := encoderPool.Get().(transform.Transformer)
	defer encoderPool.Put(encoder)

	encoded, _, err := transform.Bytes(encoder, []byte(text))
	return encoded, err
}

func SanitizePrice(price string) string {
	var result strings.Builder

	for _, r := range price {
		if r == '\u00A0' || r == '\u202F' || r == '\u2009' {
			result.WriteRune(' ')
		} else if r >= 32 && r <= 126 {
			result.WriteRune(r)
		} else if unicode.IsDigit(r) {
			result.WriteRune(r)
		} else if unicode.IsSpace(r) {
			result.WriteRune(' ')
		}
	}

	cleaned := result.String()
	cleaned = strings.Join(strings.Fields(cleaned), " ")

	return cleaned
}

func TextEncoded(line string) string {
	enc := charmap.Windows1252.NewEncoder()
	out, err := enc.String(line)
	if err != nil {
		runes := []rune(line)
		var safe strings.Builder
		for _, r := range runes {
			if r <= 0xFF {
				safe.WriteRune(r)
			} else {
				safe.WriteByte('?')
			}
		}
		out, _ = enc.String(safe.String())
	}
	return out
}
