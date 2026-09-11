package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
)

// SupplierService は仕入先マスタのビジネスロジックを抽象化するインターフェースです
type SupplierService interface {
	UpsertSupplier(supplier *model.Supplier) error
	GetAllSuppliers() ([]model.Supplier, error)
}

// supplierService は仕入先マスタのビジネスロジックを実装する構造体です
type supplierService struct {
	repo repository.SupplierRepository
}

// NewSupplierService は新しい SupplierService を作成します
func NewSupplierService(repo repository.SupplierRepository) SupplierService {
	return &supplierService{repo: repo}
}

// UpsertSupplier は仕入先マスタのレコードを挿入または更新します
func (s *supplierService) UpsertSupplier(sup *model.Supplier) error {
	if sup.SupplierID == "" || sup.SupplierName == "" {
		return fmt.Errorf("仕入先IDおよび仕入先名は必須です")
	}
	return s.repo.UpsertSupplier(sup)
}

// GetAllSuppliers は仕入先マスタの全レコードを取得します
func (s *supplierService) GetAllSuppliers() ([]model.Supplier, error) {
	return s.repo.GetAllSuppliers()
}
