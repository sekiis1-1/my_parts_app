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
	ShippingFee        float64   `json:"shipping_fee"`
	Status             string    `json:"status"` // ORDERED / PARTIAL / RECEIVED / CANCELLED
	Notes              string    `json:"notes"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`

	// 表示・参照用拡張フィールド（JOIN取得時に使用）
	SupplierName         string              `json:"supplier_name,omitempty"`
	EmployeeName         string              `json:"employee_name,omitempty"`
	AssignedEmployeeName string              `json:"assigned_employee_name,omitempty"`
	Items                []PurchaseOrderItem `json:"items,omitempty"`
}

// PurchaseOrderItem 発注明细構造体
type PurchaseOrderItem struct {
	OrderItemID int        `json:"order_item_id"`
	OrderID     int        `json:"order_id"`
	ItemID      string     `json:"item_id"`
	Quantity    int        `json:"quantity"`
	UnitPrice   float64    `json:"unit_price"`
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
