package model

import "time"

type Supplier struct {
	SupplierID    string `gorm:"primaryKey;column:supplier_id" json:"supplier_id"` // 仕入先ID
	SupplierName  string `gorm:"column:supplier_name" json:"supplier_name"`        // 会社名
	ContactPerson string `gorm:"column:contact_person" json:"contact_person"`      // 担当者名
	Phone         string `gorm:"column:phone" json:"phone"`                        // 電話番号
	Email         string `gorm:"column:email" json:"email"`                        // メールアドレス
	Notes         string `gorm:"column:notes" json:"notes"`                        // 備考
}

type SupplierItem struct {
	SupplierID          string  `gorm:"primaryKey;column:supplier_id" json:"supplier_id"`        // 仕入先ID
	ItemID              string  `gorm:"primaryKey;column:item_id" json:"item_id"`                // 品目ID
	SupplierItemNumber  string  `gorm:"column:supplier_item_number" json:"supplier_item_number"` // 仕入先品番
	LeadTimeDays        int     `gorm:"column:lead_time_days" json:"lead_time_days"`             // 標準納入日数
	MinOrderQty         int     `gorm:"column:min_order_qty" json:"min_order_qty"`               // 最小発注数量
	PackingUnitQty      int     `gorm:"column:packing_unit_qty" json:"packing_unit_qty"`         // 梱包単位数量
	IsPrimary           bool    `gorm:"column:is_primary" json:"is_primary"`                     // メイン仕入先フラグ
	LatestPurchasePrice float64 `gorm:"-" json:"latest_purchase_price,omitempty"`                // 最終取扱単価
}

type ItemPrice struct {
	PriceID        int       `gorm:"primaryKey;autoIncrement;column:price_id" json:"price_id"` // 単価履歴ID
	SupplierID     string    `gorm:"column:supplier_id" json:"supplier_id"`                    // 仕入先ID
	ItemID         string    `gorm:"column:item_id" json:"item_id"`                            // 品目ID
	PurchasePrice  float64   `gorm:"column:purchase_price" json:"purchase_price"`              // 仕入単価
	StartDate      time.Time `gorm:"column:start_date" json:"start_date"`                      // 適用開始日
	RevisionReason string    `gorm:"column:revision_reason" json:"revision_reason,omitempty"`  // 原材料高騰等の理由
}
