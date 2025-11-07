package enums

type PrintType string

const (
	PrintTypeReceipt  PrintType = "receipt"
	PrintTypeKitchen  PrintType = "kitchen"
	PrintTypeCustomer PrintType = "customer"
)

func IsValid(pType string) bool {
	switch PrintType(pType) {
	case PrintTypeReceipt, PrintTypeKitchen, PrintTypeCustomer:
		return true
	default:
		return false
	}
}

func AllPrintTypes() []PrintType {
	return []PrintType{PrintTypeReceipt, PrintTypeKitchen, PrintTypeCustomer}
}

//func (pt *PrintType) String() string {
//	return string(*pt)
//}
