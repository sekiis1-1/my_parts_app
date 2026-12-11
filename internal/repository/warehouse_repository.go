package repository

// import (
// 	"my_parts_app/internal/model"

// 	"gorm.io/gorm"
// 	"gorm.io/gorm/clause"
// )

// type WarehouseRepository interface {
// 	UpsertWarehouse(warehouse *model.Warehouse) error
// 	GetAllWarehouses() ([]model.Warehouse, error)
// }

// type warehouseRepository struct {
// 	db *gorm.DB
// }

// func NewWarehouseRepository(db *gorm.DB) WarehouseRepository {
// 	return &warehouseRepository{db: db}
// }

// func (r *warehouseRepository) UpsertWarehouse(w *model.Warehouse) error {
// 	return r.db.Clauses(clause.OnConflict{
// 		Columns:   []clause.Column{{Name: "warehouse_id"}},
// 		DoUpdates: clause.AssignmentColumns([]string{"warehouse_name"}),
// 	}).Create(w).Error
// }

// func (r *warehouseRepository) GetAllWarehouses() ([]model.Warehouse, error) {
// 	var list []model.Warehouse
// 	err := r.db.Order("warehouse_id ASC").Find(&list).Error
// 	return list, err
// }
