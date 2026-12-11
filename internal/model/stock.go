package model

// import "time"

// type Warehouse struct {
// 	WarehouseID   string `gorm:"primaryKey;column:warehouse_id" json:"warehouse_id"` // 倉庫ID
// 	WarehouseName string `gorm:"column:warehouse_name" json:"warehouse_name"`        // 倉庫名 / 保管エリア
// }

// type Stock struct {
// 	ItemID        string `gorm:"primaryKey;column:item_id" json:"item_id"`           // 品目ID
// 	WarehouseID   string `gorm:"primaryKey;column:warehouse_id" json:"warehouse_id"` // 倉庫ID
// 	CurrentStock  int    `gorm:"column:current_stock" json:"current_stock"`          // 現在在庫数
// 	RackLocation  string `gorm:"column:rack_location" json:"rack_location"`          // 棚番
// 	ItemName      string `gorm:"-" json:"item_name,omitempty"`                       // 品目名
// 	WarehouseName string `gorm:"-" json:"warehouse_name,omitempty"`                  // 倉庫名
// }

// type StockTransaction struct {
// 	TransactionID   int       `gorm:"primaryKey;autoIncrement;column:transaction_id" json:"transaction_id"` // 入出庫ID
// 	ItemID          string    `gorm:"column:item_id" json:"item_id"`                                        // 品目ID
// 	WarehouseID     string    `gorm:"column:warehouse_id" json:"warehouse_id"`                              // 倉庫ID
// 	TransactionType string    `gorm:"column:transaction_type" json:"transaction_type"`                      // "入庫", "出庫", "棚卸調整"
// 	Quantity        int       `gorm:"column:quantity" json:"quantity"`                                      // 数量
// 	ActualUnitPrice float64   `gorm:"column:actual_unit_price" json:"actual_unit_price"`                    // 確定仕入単価
// 	TransactionDate time.Time `gorm:"column:transaction_date" json:"transaction_date"`                      // 処理日時
// 	EmployeeID      string    `gorm:"column:employee_id" json:"employee_id"`                                // 担当者ID
// }
