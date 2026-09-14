package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"time"
)

// SupplierService は仕入先マスタのビジネスロジックを抽象化するインターフェースです
type SupplierService interface {
	UpsertSupplier(supplier *model.Supplier) error
	GetAllSuppliers() ([]model.Supplier, error)

	// Phase 4 追加メソッド
	UpsertSupplierItem(si *model.SupplierItem) error
	GetSupplierItemsBySupplierID(supplierID string) ([]model.SupplierItem, error)
	GetSupplierItemsByItemID(itemID string) ([]model.SupplierItem, error)
	GetPriceHistory(supplierID, itemID string) ([]model.ItemPrice, error)
}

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

// 取扱品目の更新および単価履歴の同期記録
func (s *supplierService) UpsertSupplierItem(si *model.SupplierItem) error {
	if si.SupplierID == "" || si.ItemID == "" {
		return fmt.Errorf("仕入先IDおよび品目IDは必須です")
	}

	// 1. 取扱品目の登録・更新
	if err := s.repo.UpsertSupplierItem(si); err != nil {
		return err
	}

	// 2. 単価履歴への追記記録 (改定日時のログを保持)
	priceRecord := &model.ItemPrice{
		SupplierID: si.SupplierID,
		ItemID:     si.ItemID,
		UnitPrice:  si.UnitPrice,
		StartDate:  time.Now(),
	}
	return s.repo.AddItemPrice(priceRecord)
}

func (s *supplierService) GetSupplierItemsBySupplierID(supplierID string) ([]model.SupplierItem, error) {
	if supplierID == "" {
		return nil, fmt.Errorf("supplier_id を指定してください")
	}
	return s.repo.GetSupplierItemsBySupplierID(supplierID)
}

func (s *supplierService) GetSupplierItemsByItemID(itemID string) ([]model.SupplierItem, error) {
	if itemID == "" {
		return nil, fmt.Errorf("item_id を指定してください")
	}
	return s.repo.GetSupplierItemsByItemID(itemID)
}

func (s *supplierService) GetPriceHistory(supplierID, itemID string) ([]model.ItemPrice, error) {
	if supplierID == "" || itemID == "" {
		return nil, fmt.Errorf("supplier_id と item_id の両方を指定してください")
	}
	return s.repo.GetPriceHistory(supplierID, itemID)
}
