package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
)

type WarehouseService struct {
	repo *repository.WarehouseRepository
}

func NewWarehouseService(repo *repository.WarehouseRepository) *WarehouseService {
	return &WarehouseService{repo: repo}
}

func (s *WarehouseService) GetWarehouses() ([]model.Warehouse, error) {
	return s.repo.GetAll()
}

func (s *WarehouseService) CreateWarehouse(w *model.Warehouse) error {
	if w.WarehouseName == "" {
		return fmt.Errorf("倉庫名は必須項目です")
	}

	if w.WarehouseID == "" {
		count, err := s.repo.GetCount()
		if err != nil {
			return fmt.Errorf("倉庫IDの採番に失敗しました: %w", err)
		}
		w.WarehouseID = fmt.Sprintf("WH-%05d", count+1)
	}

	return s.repo.Create(w)
}
