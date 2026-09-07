package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
)

type SupplierService struct {
	repo *repository.SupplierRepository
}

func NewSupplierService(repo *repository.SupplierRepository) *SupplierService {
	return &SupplierService{repo: repo}
}

func (s *SupplierService) GetSuppliers() ([]model.Supplier, error) {
	return s.repo.GetAll()
}

func (s *SupplierService) CreateSupplier(supplier *model.Supplier) error {
	if supplier.SupplierName == "" {
		return fmt.Errorf("仕入先名は必須項目です")
	}

	if supplier.SupplierID == "" {
		count, err := s.repo.GetCount()
		if err != nil {
			return fmt.Errorf("仕入先IDの採番に失敗しました: %w", err)
		}
		supplier.SupplierID = fmt.Sprintf("SUP-%05d", count+1)
	}

	return s.repo.Create(supplier)
}
