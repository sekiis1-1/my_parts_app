package model

import "time"

// Stock は拠点ごとの品目現在庫と棚番を表します
type Stock struct {
	ItemID       string `json:"item_id"`
	WarehouseID  string `json:"warehouse_id"`
	CurrentStock int    `json:"current_stock"`
	RackLocation string `json:"rack_location"`
}

// StockTransaction は入出庫の変動記録を表します
type StockTransaction struct {
	TransactionID   string    `json:"transaction_id"`
	ItemID          string    `json:"item_id"`
	WarehouseID     string    `json:"warehouse_id"`
	TransactionType string    `json:"transaction_type"` // 入庫, 出庫, 棚卸調整
	Quantity        int       `json:"quantity"`
	ActualUnitPrice float64   `json:"actual_unit_price"`
	TransactionDate time.Time `json:"transaction_date"`
	EmployeeID      string    `json:"employee_id"`
}
