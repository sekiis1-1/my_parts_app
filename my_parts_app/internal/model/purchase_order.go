package model

import "time"

type PurchaseOrder struct {
	OrderID            int       `gorm:"primaryKey;autoIncrement;column:order_id" json:"order_id"` // 発注ID
	OrderDate          string    `gorm:"column:order_date" json:"order_date"`                      // 発注日時
	SupplierID         string    `gorm:"column:supplier_id" json:"supplier_id"`                    // 仕入先ID
	EmployeeID         string    `gorm:"column:employee_id" json:"employee_id"`                    // 担当者ID
	SiteName           string    `gorm:"column:site_name" json:"site_name"`                        // 発注先サイト名
	AssignedEmployeeID string    `gorm:"column:assigned_employee_id" json:"assigned_employee_id"`  // 割当者ID
	ShippingFee        float64   `gorm:"column:shipping_fee" json:"shipping_fee"`                  // 送料
	Status             string    `gorm:"column:status" json:"status"`                              // 発注状態
	Notes              string    `gorm:"column:notes" json:"notes"`                                // 発注備考
	CreatedAt          time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`       // 作成日時
	UpdatedAt          time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`       // 更新日時

	SupplierName         string              `gorm:"-" json:"supplier_name,omitempty"`          // 仕入先名
	EmployeeName         string              `gorm:"-" json:"employee_name,omitempty"`          // 担当者名
	AssignedEmployeeName string              `gorm:"-" json:"assigned_employee_name,omitempty"` // 割当者名
	Items                []PurchaseOrderItem `gorm:"-" json:"items,omitempty"`                  // 明細
}

type PurchaseOrderItem struct {
	OrderItemID int        `gorm:"primaryKey;autoIncrement;column:order_item_id" json:"order_item_id"` // 明細ID
	OrderID     int        `gorm:"column:order_id" json:"order_id"`                                    // 発注ID
	ItemID      string     `gorm:"column:item_id" json:"item_id"`                                      // 品目ID
	Quantity    int        `gorm:"column:quantity" json:"quantity"`                                    // 数量
	UnitPrice   float64    `gorm:"column:unit_price" json:"unit_price"`                                // 単価
	ShippingFee float64    `gorm:"column:shipping_fee" json:"shipping_fee"`                            // 送料
	ReceivedAt  *time.Time `gorm:"column:received_at" json:"received_at,omitempty"`                    // 入荷日時
	ShippedAt   *time.Time `gorm:"column:shipped_at" json:"shipped_at,omitempty"`                      // 発送日時
	ItemNotes   string     `gorm:"column:item_notes" json:"item_notes"`                                // 備考
	CreatedAt   time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`                 // 作成日時
	UpdatedAt   time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`                 // 更新日時

	Maker      string `gorm:"-" json:"maker,omitempty"`       // メーカー
	ItemName   string `gorm:"-" json:"item_name,omitempty"`   // 品名
	ItemNumber string `gorm:"-" json:"item_number,omitempty"` // 型式 / メーカー品番
	Unit       string `gorm:"-" json:"unit,omitempty"`        // 数量単位
}

type BulkCreatePurchaseOrderInput struct {
	OrderDate          string                        `json:"order_date"`           // 発注日時
	EmployeeID         string                        `json:"employee_id"`          // 担当者ID
	SiteName           string                        `json:"site_name"`            // 発注先サイト名
	AssignedEmployeeID string                        `json:"assigned_employee_id"` // 割当者ID
	Notes              string                        `json:"notes"`                // 備考
	Items              []BulkCreatePurchaseItemInput `json:"items"`                // 明細
}

type BulkCreatePurchaseItemInput struct {
	SupplierID  string  `json:"supplier_id"`  // 仕入先ID
	ItemID      string  `json:"item_id"`      // 品目ID
	Quantity    int     `json:"quantity"`     // 数量
	UnitPrice   float64 `json:"unit_price"`   // 単価
	ShippingFee float64 `json:"shipping_fee"` // 送料
	ItemNotes   string  `json:"item_notes"`   // 備考
}
