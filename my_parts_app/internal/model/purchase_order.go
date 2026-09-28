package model

import "time"

// PurchaseOrder 発注ヘッダー構造体
type PurchaseOrder struct {
	OrderID            int       `json:"order_id"`
	OrderDate          string    `json:"order_date"` // YYYY-MM-DD
	SupplierID         string    `json:"supplier_id"`
	EmployeeID         string    `json:"employee_id"`
	SiteName           string    `json:"site_name"`
	AssignedEmployeeID string    `json:"assigned_employee_id"`
	ShippingFee        float64   `json:"shipping_fee"` // 全明細の送料合計額
	Status             string    `json:"status"`       // ORDERED / PARTIAL / RECEIVED / CANCELLED
	Notes              string    `json:"notes"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`

	// 表示・参照用拡張フィールド（JOIN取得時に使用）
	SupplierName         string              `json:"supplier_name,omitempty"`
	EmployeeName         string              `json:"employee_name,omitempty"`
	AssignedEmployeeName string              `json:"assigned_employee_name,omitempty"`
	Items                []PurchaseOrderItem `json:"items,omitempty"`
}

// PurchaseOrderItem 発注明細構造体
type PurchaseOrderItem struct {
	OrderItemID int        `json:"order_item_id"`
	OrderID     int        `json:"order_id"`
	ItemID      string     `json:"item_id"`
	Quantity    int        `json:"quantity"`
	UnitPrice   float64    `json:"unit_price"`
	ShippingFee float64    `json:"shipping_fee"`          // ★明細ごとの送料を追加
	ReceivedAt  *time.Time `json:"received_at,omitempty"` // 未入荷時は nil (NULL)
	ShippedAt   *time.Time `json:"shipped_at,omitempty"`  // 未発送時は nil (NULL)
	ItemNotes   string     `json:"item_notes"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// 表示・参照用拡張フィールド（items マスタ取得時に使用）
	Maker      string `json:"maker,omitempty"`
	ItemName   string `json:"item_name,omitempty"`
	ItemNumber string `json:"item_number,omitempty"`
	Unit       string `json:"unit,omitempty"`
}

// BulkCreatePurchaseOrderInput 現場起点での一括発注用リクエスト構造体
type BulkCreatePurchaseOrderInput struct {
	OrderDate          string                        `json:"order_date"`
	EmployeeID         string                        `json:"employee_id"`
	SiteName           string                        `json:"site_name"`
	AssignedEmployeeID string                        `json:"assigned_employee_id"`
	Notes              string                        `json:"notes"`
	Items              []BulkCreatePurchaseItemInput `json:"items"`
}

// BulkCreatePurchaseItemInput 一括発注時の明細要素
type BulkCreatePurchaseItemInput struct {
	SupplierID  string  `json:"supplier_id"` // ★明細単位で仕入先を指定
	ItemID      string  `json:"item_id"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	ShippingFee float64 `json:"shipping_fee"` // ★明細ごとの送料
	ItemNotes   string  `json:"item_notes"`
}
