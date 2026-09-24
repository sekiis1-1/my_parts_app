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
	SupplierID         string `json:"supplier_id"`          // 仕入先ID
	ItemID             string `json:"item_id"`              // 品目ID
	SupplierItemNumber string `json:"supplier_item_number"` // 仕入先品番
	LeadTimeDays       int    `json:"lead_time_days"`       // 標準納入日数
	MinOrderQty        int    `json:"min_order_qty"`        // 最小発注数量
	PackingUnitQty     int    `json:"packing_unit_qty"`     // 梱包単位数量
	IsPrimary          bool   `json:"is_primary"`           // メイン仕入先フラグ
	// レスポンス取得用の補助フィールド（DBテーブルには非保持）
	LatestPurchasePrice float64 `json:"latest_purchase_price,omitempty"` // 最終取扱単価
}

// ItemPrice は仕入単価履歴のデータ構造
type ItemPrice struct {
	PriceID        int       `json:"price_id"`                  // 単価履歴ID
	SupplierID     string    `json:"supplier_id"`               // 仕入先ID
	ItemID         string    `json:"item_id"`                   // 品目ID
	PurchasePrice  float64   `json:"purchase_price"`            // 仕入単価
	StartDate      time.Time `json:"start_date"`                // 適用開始日
	RevisionReason string    `json:"revision_reason,omitempty"` // 原材料高騰等の理由
}
