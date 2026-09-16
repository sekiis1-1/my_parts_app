package model

import (
	"time"
)

// Supplier は仕入先マスタのデータ構造
type Supplier struct {
	SupplierID    string `json:"supplier_id"`    // 仕入先ID (例: SUP-001)
	SupplierName  string `json:"supplier_name"`  // 会社名
	ContactPerson string `json:"contact_person"` // 担当者名
	Phone         string `json:"phone"`          // 電話番号
	Email         string `json:"email"`          // メールアドレス
	Notes         string `json:"notes"`          // 備考
}

// SupplierItem は仕入先取扱品目のデータ構造
type SupplierItem struct {
	SupplierID         string `json:"supplier_id"`
	ItemID             string `json:"item_id"`
	SupplierItemNumber string `json:"supplier_item_number"`
	LeadTimeDays       int    `json:"lead_time_days"`
	MinOrderQty        int    `json:"min_order_qty"`
	PackingUnitQty     int    `json:"packing_unit_qty"`
	IsPrimary          bool   `json:"is_primary"`
	// レスポンス取得用の補助フィールド（DBテーブルには非保持）
	LatestPurchasePrice float64 `json:"latest_purchase_price,omitempty"`
}

// ItemPrice は仕入単価履歴のデータ構造
type ItemPrice struct {
	PriceID        int       `json:"price_id"`
	SupplierID     string    `json:"supplier_id"`
	ItemID         string    `json:"item_id"`
	PurchasePrice  float64   `json:"purchase_price"`
	StartDate      time.Time `json:"start_date"`
	RevisionReason string    `json:"revision_reason,omitempty"`
}
