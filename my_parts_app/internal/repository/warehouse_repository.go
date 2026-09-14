package repository

import (
	"database/sql"
	"my_parts_app/internal/model"
)

// WarehouseRepository は倉庫マスタのデータ操作を抽象化するインターフェースです
type WarehouseRepository interface {
	UpsertWarehouse(warehouse *model.Warehouse) error
	GetAllWarehouses() ([]model.Warehouse, error)
}

// warehouseRepository は倉庫マスタのデータ操作を実装する構造体です
type warehouseRepository struct {
	db *sql.DB
}

// NewWarehouseRepository は新しい WarehouseRepository を作成します
func NewWarehouseRepository(db *sql.DB) WarehouseRepository {
	return &warehouseRepository{db: db}
}

// UpsertWarehouse は倉庫マスタのレコードを挿入または更新します
func (r *warehouseRepository) UpsertWarehouse(w *model.Warehouse) error {
	query := `
	INSERT INTO warehouses (warehouse_id, warehouse_name)
	VALUES (?, ?)
	ON CONFLICT(warehouse_id) DO UPDATE SET
		warehouse_name = excluded.warehouse_name;
	`
	// クエリを実行して倉庫マスタのレコードを挿入または更新
	_, err := r.db.Exec(query, w.WarehouseID, w.WarehouseName)
	return err
}

// GetAllWarehouses は倉庫マスタの全レコードを取得します
func (r *warehouseRepository) GetAllWarehouses() ([]model.Warehouse, error) {
	query := `SELECT warehouse_id, warehouse_name FROM warehouses ORDER BY warehouse_id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 倉庫マスタの全レコードを取得してリストに格納
	list := make([]model.Warehouse, 0)
	for rows.Next() {
		var w model.Warehouse
		if err := rows.Scan(&w.WarehouseID, &w.WarehouseName); err != nil {
			return nil, err
		}
		list = append(list, w)
	}
	return list, nil
}
