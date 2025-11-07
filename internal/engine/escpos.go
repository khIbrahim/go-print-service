package engine

// EscInit ESC @ : Ré initialise l'imprimante
var EscInit = []byte{0x1B, 0x40}

// FsExitDBCS FS . : Ré initialise le mode DBCS
var FsExitDBCS = []byte{0x1C, 0x2E}

// EscCharsetFrance ESC R 3 : Sélectionne jeu international France
var EscCharsetFrance = []byte{0x1B, 0x52, 0x03}

// EscCodePage1252 ESC t 16 : Code page 1252 (Windows Eastern Europe)
var EscCodePage1252 = []byte{0x1B, 0x74, 0x10}

var (
	EscAlignLeft   = []byte{0x1B, 0x61, 0x00}
	EscAlignCenter = []byte{0x1B, 0x61, 0x01}
	EscAlignRight  = []byte{0x1B, 0x61, 0x02}
)

var (
	EscBoldOn    = []byte{0x1B, 0x45, 0x01}
	EscBoldOff   = []byte{0x1B, 0x45, 0x00}
	EscDoubleOn  = []byte{0x1B, 0x21, 0x30}
	EscDoubleOff = []byte{0x1B, 0x21, 0x00}
)

// EscCutFull GS V 0 : coupe compète
var EscCutFull = []byte{0x1D, 0x56, 0x00}

// EscCutPartial GS V 66 : Coupe partielle avec avance papier
var EscCutPartial = []byte{0x1D, 0x56, 0x42, 0x00}

func GetInitSequence() []byte {
	seq := make([]byte, 0, 16)
	seq = append(seq, EscInit...)          // 1. Reset
	seq = append(seq, FsExitDBCS...)       // 2. DBCS OFF
	seq = append(seq, EscCharsetFrance...) // 3. Jeu international France
	seq = append(seq, EscCodePage1252...)  // 4. Code Page 1252
	return seq
}

// Barcode
var (
	// EscBarcodeCmd GS k : imprimer code-barre
	EscBarcodeCmd = []byte{0x1D, 0x6B}

	// EscBarcodeHeight GS h : InfiniDB hauteur
	EscBarcodeHeight = []byte{0x1D, 0x68}

	// EscBarcodeWidth GS w : Définir largeur
	EscBarcodeWidth = []byte{0x1D, 0x77}

	// EscBarcodeHRI GS H : Position du texte HRI
	EscBarcodeHRI = []byte{0x1D, 0x48}

	// EscBarcodeFont GS f : Police du texte HRI
	EscBarcodeFont = []byte{0x1D, 0x66}
)
