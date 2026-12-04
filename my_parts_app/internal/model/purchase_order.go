package model

import "time"

// 1層目: 発注ヘッダー (仕入先ごとの発注単位)
type PurchaseOrder struct {
	OrderID     int       `gorm:"primaryKey;autoIncrement;column:order_id" json:"order_id"`
	OrderDate   string    `gorm:"column:order_date" json:"order_date"`                // 発注日時
	SupplierID  string    `gorm:"column:supplier_id" json:"supplier_id"`              // 仕入先ID
	EmployeeID  string    `gorm:"column:employee_id" json:"employee_id"`              // 担当者ID
	ShippingFee float64   `gorm:"column:shipping_fee" json:"shipping_fee"`            // 送料
	Status      string    `gorm:"column:status" json:"status"`                        // 発注状態
	Notes       string    `gorm:"column:notes" json:"notes"`                          // 発注備考
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"` // 作成日時
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"` // 更新日時

	SupplierName string              `gorm:"-" json:"supplier_name,omitempty"`          // 仕入先名
	EmployeeName string              `gorm:"-" json:"employee_name,omitempty"`          // 担当者名
	Sites        []PurchaseOrderSite `gorm:"foreignKey:OrderID" json:"sites,omitempty"` // 2層目: 現場グループ
}

// 2層目: 発注現場グループ
type PurchaseOrderSite struct {
	OrderSiteID        int       `gorm:"primaryKey;autoIncrement;column:order_site_id" json:"order_site_id"` // 現場グループID
	OrderID            int       `gorm:"column:order_id" json:"order_id"`                                    // 発注ID
	SiteName           string    `gorm:"column:site_name" json:"site_name"`                                  // 現場名
	AssignedEmployeeID string    `gorm:"column:assigned_employee_id" json:"assigned_employee_id"`            // 現場担当者ID
	CreatedAt          time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`                 // 作成日時
	UpdatedAt          time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`                 // 更新日時

	AssignedEmployeeName string              `gorm:"-" json:"assigned_employee_name,omitempty"`     // 現場担当者名
	Items                []PurchaseOrderItem `gorm:"foreignKey:OrderSiteID" json:"items,omitempty"` // 3層目: 明細
}

// 3層目: 発注明細
type PurchaseOrderItem struct {
	OrderItemID int        `gorm:"primaryKey;autoIncrement;column:order_item_id" json:"order_item_id"` // 明細ID
	OrderID     int        `gorm:"column:order_id;not null" json:"order_id"`
	OrderSiteID *int       `gorm:"column:order_site_id" json:"order_site_id"`          // 現場グループID
	ItemID      string     `gorm:"column:item_id" json:"item_id"`                      // 品目ID
	Quantity    int        `gorm:"column:quantity" json:"quantity"`                    // 数量
	UnitPrice   float64    `gorm:"column:unit_price" json:"unit_price"`                // 単価
	ShippingFee float64    `gorm:"column:shipping_fee" json:"shipping_fee"`            // 送料
	ReceivedAt  *time.Time `gorm:"column:received_at" json:"received_at,omitempty"`    // 入荷日時
	ShippedAt   *time.Time `gorm:"column:shipped_at" json:"shipped_at,omitempty"`      // 発送日時
	ItemNotes   string     `gorm:"column:item_notes" json:"item_notes"`                // 備考
	CreatedAt   time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"` // 作成日時
	UpdatedAt   time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"` // 更新日時

	Maker      string `gorm:"column:maker" json:"maker"`             // メーカー
	ItemName   string `gorm:"column:item_name" json:"item_name"`     // 品名
	ItemNumber string `gorm:"column:item_number" json:"item_number"` // 型式 / メーカー品番
	Unit       string `gorm:"column:unit" json:"unit"`               // 数量単位
}

// 現場起点一括発注用インプット
type BulkCreatePurchaseOrderInput struct {
	OrderDate          string                        `json:"order_date"`           // 発注日時
	EmployeeID         string                        `json:"employee_id"`          // 発注登録者ID
	SiteName           string                        `json:"site_name"`            // 現場名
	AssignedEmployeeID string                        `json:"assigned_employee_id"` // 現場担当者ID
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

// InlineNewItemInput は発注と同時に新規品目（および新規メーカー）を登録する際の入力です
type InlineNewItemInput struct {
	Maker      string `json:"maker"`
	IsNewMaker bool   `json:"is_new_maker"`
	ItemName   string `json:"item_name"`
	ItemNumber string `json:"item_number"`
	Unit       string `json:"unit"`
}

// IntegratedOrderItemInput は新規品目登録を含む統合発注登録用の明細入力です
type IntegratedOrderItemInput struct {
	SupplierID      string              `json:"supplier_id"`
	NewSupplierName string              `json:"new_supplier_name"`
	ItemID          string              `json:"item_id"`
	NewItem         *InlineNewItemInput `json:"new_item,omitempty"`
	Quantity        int                 `json:"quantity"`
	UnitPrice       float64             `json:"unit_price"`
	ShippingFee     float64             `json:"shipping_fee"`
	ItemNotes       string              `json:"item_notes"`
}

// IntegratedOrderSiteInput は仕入先起点統合発注の現場グループ入力です
type IntegratedOrderSiteInput struct {
	SiteName           string                     `json:"site_name"`
	AssignedEmployeeID string                     `json:"assigned_employee_id"`
	Items              []IntegratedOrderItemInput `json:"items"`
}

// IntegratedCreatePurchaseOrderInput は仕入先起点の統合発注登録リクエストです
type IntegratedCreatePurchaseOrderInput struct {
	OrderDate       string                     `json:"order_date"`
	SupplierID      string                     `json:"supplier_id"`
	NewSupplierName string                     `json:"new_supplier_name"`
	EmployeeID      string                     `json:"employee_id"`
	Notes           string                     `json:"notes"`
	Sites           []IntegratedOrderSiteInput `json:"sites"`
}

// IntegratedBulkCreatePurchaseOrderInput は現場起点一括の統合発注登録リクエストです
type IntegratedBulkCreatePurchaseOrderInput struct {
	OrderDate          string                     `json:"order_date"`
	EmployeeID         string                     `json:"employee_id"`
	SiteName           string                     `json:"site_name"`
	AssignedEmployeeID string                     `json:"assigned_employee_id"`
	Notes              string                     `json:"notes"`
	Items              []IntegratedOrderItemInput `json:"items"`
}
