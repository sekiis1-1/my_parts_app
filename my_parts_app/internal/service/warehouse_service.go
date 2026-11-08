package service

// import (
// 	"fmt"
// 	"my_parts_app/internal/model"
// 	"my_parts_app/internal/repository"
// )

// type WarehouseService interface {
// 	UpsertWarehouse(warehouse *model.Warehouse) error
// 	GetAllWarehouses() ([]model.Warehouse, error)
// }

// type warehouseService struct {
// 	repo repository.WarehouseRepository
// }

// func NewWarehouseService(repo repository.WarehouseRepository) WarehouseService {
// 	return &warehouseService{repo: repo}
// }

// // UpsertWarehouse は倉庫マスタのレコードを挿入または更新します
// func (s *warehouseService) UpsertWarehouse(w *model.Warehouse) error {
// 	if w.WarehouseID == "" || w.WarehouseName == "" {
// 		return fmt.Errorf("倉庫IDおよび倉庫名は必須です")
// 	}
// 	return s.repo.UpsertWarehouse(w)
// }

// // GetAllWarehouses は倉庫マスタの全レコードを取得します
// func (s *warehouseService) GetAllWarehouses() ([]model.Warehouse, error) {
// 	return s.repo.GetAllWarehouses()
// }
