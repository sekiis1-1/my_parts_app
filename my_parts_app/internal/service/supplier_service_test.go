package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"strings"
	"testing"

	"github.com/cockroachdb/errors"
	"gorm.io/gorm"
)

type stubSupplierRepo struct {
	suppliers map[string]model.Supplier
}

func newStubSupplierRepo() *stubSupplierRepo {
	return &stubSupplierRepo{suppliers: make(map[string]model.Supplier)}
}

func (r *stubSupplierRepo) UpsertSupplier(s *model.Supplier) error {
	r.suppliers[s.SupplierID] = *s
	return nil
}

func (r *stubSupplierRepo) GetAllSuppliers() ([]model.Supplier, error) {
	var list []model.Supplier
	for _, s := range r.suppliers {
		list = append(list, s)
	}
	return list, nil
}

func (r *stubSupplierRepo) UpsertSupplierItem(si *model.SupplierItem) error { return nil }
func (r *stubSupplierRepo) EnsureSupplierItem(tx *gorm.DB, supplierID, itemID string) error {
	return nil
}
func (r *stubSupplierRepo) GetSupplierItemsBySupplierID(supplierID string) ([]model.SupplierItem, error) {
	return nil, nil
}
func (r *stubSupplierRepo) GetSupplierItemsByItemID(itemID string) ([]model.SupplierItem, error) {
	return nil, nil
}
func (r *stubSupplierRepo) AddItemPrice(tx *gorm.DB, ip *model.ItemPrice) error { return nil }
func (r *stubSupplierRepo) UpsertItemPriceFromCSV(ip *model.ItemPrice) error    { return nil }
func (r *stubSupplierRepo) GetPriceHistory(supplierID, itemID string) ([]model.ItemPrice, error) {
	return nil, nil
}
func (r *stubSupplierRepo) GetAllSupplierItems() ([]model.SupplierItem, error) { return nil, nil }
func (r *stubSupplierRepo) GetAllItemPrices() ([]model.ItemPrice, error)       { return nil, nil }

func TestValidateAndGetSupplierID_PreservesNameAndUsesMaxSequence(t *testing.T) {
	repo := newStubSupplierRepo()
	repo.suppliers["SUP-001"] = model.Supplier{SupplierID: "SUP-001", SupplierName: "不明"}
	repo.suppliers["SUP-002"] = model.Supplier{SupplierID: "SUP-002", SupplierName: "株式会社ジャスター機器"}
	repo.suppliers["SUP-8829"] = model.Supplier{SupplierID: "SUP-8829", SupplierName: "ふがふが製作所"}

	svc := NewSupplierService(repo)

	// 1. 空文字はデフォルト仕入先 SUP-001
	id, err := svc.ValidateAndGetSupplierID("　 ")
	if err != nil {
		t.Fatalf("unexpected error for empty: %v", err)
	}
	if id != "SUP-001" {
		t.Fatalf("expected SUP-001, got %s", id)
	}

	// 2. 既存 supplier_id 指定（小文字でも一致）で新規登録されないこと
	id, err = svc.ValidateAndGetSupplierID("sup-002")
	if err != nil {
		t.Fatalf("unexpected error for existing id: %v", err)
	}
	if id != "SUP-002" {
		t.Fatalf("expected SUP-002, got %s", id)
	}
	if len(repo.suppliers) != 3 {
		t.Fatalf("expected no new supplier added, got %d", len(repo.suppliers))
	}

	// 3. 法人格あり/なしの名寄せ一致
	id, err = svc.ValidateAndGetSupplierID("ジャスター機器")
	if err != nil {
		t.Fatalf("unexpected error for normalized name match: %v", err)
	}
	if id != "SUP-002" {
		t.Fatalf("expected SUP-002, got %s", id)
	}

	// 4. 新規仕入先は maxSeq+1 で採番され、法人格・大文字小文字が保持されること
	id, err = svc.ValidateAndGetSupplierID("　株式会社HOKUYO商事　")
	if err != nil {
		t.Fatalf("unexpected error for new supplier: %v", err)
	}
	if id != "SUP-8830" {
		t.Fatalf("expected SUP-8830, got %s", id)
	}
	created := repo.suppliers["SUP-8830"]
	if created.SupplierName != "株式会社HOKUYO商事" {
		t.Fatalf("expected preserved supplier name '株式会社HOKUYO商事', got %q", created.SupplierName)
	}
}

type failingGetAllSuppliersRepo struct {
	*stubSupplierRepo
}

func (r *failingGetAllSuppliersRepo) GetAllSuppliers() ([]model.Supplier, error) {
	return nil, errors.New("db connection lost")
}

func TestUpsertSupplier_PropagatesGetAllSuppliersError(t *testing.T) {
	svc := NewSupplierService(&failingGetAllSuppliersRepo{stubSupplierRepo: newStubSupplierRepo()})
	err := svc.UpsertSupplier(&model.Supplier{
		SupplierID:   "SUP-010",
		SupplierName: "テスト仕入先",
	})
	if err == nil {
		t.Fatalf("expected error from GetAllSuppliers, got nil")
	}
	if !strings.Contains(err.Error(), "仕入先重複チェック用の既存仕入先取得エラー") {
		t.Fatalf("expected wrapped context, got %q", err.Error())
	}
	if !strings.Contains(fmt.Sprintf("%+v", err), "supplier_service.go") {
		t.Fatalf("expected stack trace in %%+v, got:\n%+v", err)
	}
}
