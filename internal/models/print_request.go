package models

import (
	"encoding/json"
	"time"
)

type PrintRequest struct {
	OrderNumber   string            `json:"order_number"`
	OrderType     string            `json:"order_type"`
	CreatedAt     time.Time         `json:"created_at"`
	Store         StoreInfo         `json:"store"`
	Delivery      DeliveryInfo      `json:"delivery"`
	Items         []ItemInfo        `json:"items"`
	Pricing       PricingInfo       `json:"pricing"`
	Notes         string            `json:"special_instructions"`
	Creator       string            `json:"creator"`
	Printings     map[string]string `json:"print"`
	PaymentMethod string            `json:"payment_method"`
}

type StoreInfo struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
}

type DeliveryInfo struct {
	Address      string `json:"address"`
	ContactName  string `json:"contact_name"`
	ContactPhone string `json:"contact_phone"`
	Notes        string `json:"notes"`
	FeeCents     int    `json:"fee_cents"`
}

type ItemInfo struct {
	Name        string             `json:"name" binding:"required"`
	Quantity    int                `json:"quantity" binding:"required,gt=0"`
	UnitPrice   string             `json:"unit_price" binding:"required"`
	TotalPrice  string             `json:"total_price" binding:"required"`
	Options     []ModificationInfo `json:"options"`
	Ingredients []ModificationInfo `json:"ingredients"`
	Notes       string             `json:"notes"`
}

type ModificationInfo struct {
	Name     string `json:"name" binding:"required"`
	Action   string `json:"action,omitempty"` // "add" | "remove" (pour ingredients)
	Price    string `json:"price,omitempty"`
	Quantity int    `json:"quantity,omitempty"`
}

type PricingInfo struct {
	Subtotal    string `json:"subtotal" binding:"required"`
	Tax         string `json:"tax"`
	Discount    string `json:"discount"`
	DeliveryFee string `json:"delivery_fee"`
	Total       string `json:"total" binding:"required"`
	Currency    string `json:"currency"`
}

func (r PrintRequest) ToRawData() ([]byte, error) {
	return json.Marshal(r)
}
