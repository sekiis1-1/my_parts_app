package model

import (
	"time"
)

// Supplier は仕入先マスタのデータ構造を表します
type Supplier struct {
	SupplierID    string `json:"supplier_id"`    // 仕入先ID (例: SUP-001)
	SupplierName  string `json:"supplier_name"`  // 会社名
	ContactPerson string `json:"contact_person"` // 担当者名
	Phone         string `json:"phone"`          // 電話番号
	Email         string `json:"email"`          // メールアドレス
	Notes         string `json:"notes"`          // 備考
}

type SupplierItem struct {
	SupplierID         string  `json:"supplier_id"`
	ItemID             string  `json:"item_id"`
	SupplierItemNumber string  `json:"supplier_item_number"`
	UnitPrice          float64 `json:"unit_price"`
	LeadTime           int     `json:"lead_time"`
	IsPrimary          bool    `json:"is_primary"`
}

type ItemPrice struct {
	PriceID    int       `json:"price_id"`
	SupplierID string    `json:"supplier_id"`
	ItemID     string    `json:"item_id"`
	UnitPrice  float64   `json:"unit_price"`
	StartDate  time.Time `json:"start_date"`
}
