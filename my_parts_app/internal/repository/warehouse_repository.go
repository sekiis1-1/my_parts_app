package repository

import (
	"database/sql"
	"my_parts_app/internal/model"
)

type WarehouseRepository struct {
	db *sql.DB
}

func NewWarehouseRepository(db *sql.DB) *WarehouseRepository {
	return &WarehouseRepository{db: db}
}

func (r *WarehouseRepository) GetAll() ([]model.Warehouse, error) {
	query := `SELECT warehouse_id, warehouse_name FROM warehouses`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var warehouses []model.Warehouse
	for rows.Next() {
		var w model.Warehouse
		if err := rows.Scan(&w.WarehouseID, &w.WarehouseName); err != nil {
			return nil, err
		}
		warehouses = append(warehouses, w)
	}
	return warehouses, nil
}

func (r *WarehouseRepository) GetCount() (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM warehouses`).Scan(&count)
	return count, err
}

func (r *WarehouseRepository) Create(w *model.Warehouse) error {
	query := `INSERT INTO warehouses (warehouse_id, warehouse_name) VALUES (?, ?)`
	_, err := r.db.Exec(query, w.WarehouseID, w.WarehouseName)
	return err
}
