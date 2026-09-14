package model

import "time"

// Warehouse は拠点・倉庫マスタのデータ構造を表します
type Warehouse struct {
	WarehouseID   string `json:"warehouse_id"`   // 倉庫ID (例: WH-00001)
	WarehouseName string `json:"warehouse_name"` // 倉庫名 / 保管エリア
}

type Stock struct {
	ItemID        string `json:"item_id"`
	WarehouseID   string `json:"warehouse_id"`
	CurrentStock  int    `json:"current_stock"`
	RackLocation  string `json:"rack_location"`
	ItemName      string `json:"item_name,omitempty"`
	WarehouseName string `json:"warehouse_name,omitempty"`
}

type StockTransaction struct {
	TransactionID   int       `json:"transaction_id"`
	ItemID          string    `json:"item_id"`
	WarehouseID     string    `json:"warehouse_id"`
	TransactionType string    `json:"transaction_type"` // "入庫", "出庫", "棚卸調整"
	Quantity        int       `json:"quantity"`
	ActualUnitPrice float64   `json:"actual_unit_price"`
	TransactionDate time.Time `json:"transaction_date"`
	EmployeeID      string    `json:"employee_id"`
}
