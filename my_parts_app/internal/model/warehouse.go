package model

// Warehouse は拠点・倉庫マスタのデータ構造を表します
type Warehouse struct {
	WarehouseID   string `json:"warehouse_id"`   // 倉庫ID (例: WH-00001)
	WarehouseName string `json:"warehouse_name"` // 倉庫名 / 保管エリア
}
