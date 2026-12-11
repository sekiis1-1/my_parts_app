package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"strings"
	"testing"
	"time"

	"github.com/cockroachdb/errors"
)

type stubItemRepo struct {
	items map[string]model.Item
}

func newStubItemRepo() *stubItemRepo {
	return &stubItemRepo{items: make(map[string]model.Item)}
}

func (r *stubItemRepo) UpsertItem(item *model.Item) error {
	cp := *item
	if cp.CreatedAt.IsZero() {
		cp.CreatedAt = time.Now()
	}
	cp.UpdatedAt = time.Now()
	r.items[cp.ItemID] = cp
	return nil
}

func (r *stubItemRepo) GetAllItems() ([]model.Item, error) {
	var res []model.Item
	for _, it := range r.items {
		res = append(res, it)
	}
	return res, nil
}

func (r *stubItemRepo) GetItemByID(id string) (*model.Item, error) {
	it, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	cp := it
	return &cp, nil
}

func (r *stubItemRepo) GetItemByItemNumber(itemNumber string) (*model.Item, error) {
	for _, it := range r.items {
		if it.ItemNumber == itemNumber {
			cp := it
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *stubItemRepo) GetCountByPrefix(prefix string) (int, error) {
	count := 0
	for id := range r.items {
		if strings.HasPrefix(id, prefix) {
			count++
		}
	}
	return count, nil
}

func (r *stubItemRepo) GetItemIDsByPrefix(prefix string) ([]string, error) {
	var ids []string
	for id := range r.items {
		if strings.HasPrefix(id, prefix) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

type stubMakerRepo struct {
	makers map[string]model.Maker
}

func newStubMakerRepo() *stubMakerRepo {
	return &stubMakerRepo{makers: make(map[string]model.Maker)}
}

func (r *stubMakerRepo) UpsertMaker(m *model.Maker) error {
	r.makers[m.MakerID] = *m
	return nil
}

func (r *stubMakerRepo) GetAllMakers() ([]model.Maker, error) {
	var res []model.Maker
	for _, m := range r.makers {
		res = append(res, m)
	}
	return res, nil
}

func (r *stubMakerRepo) GetMakerByName(name string) (*model.Maker, error) {
	for _, m := range r.makers {
		if m.MakerName == name {
			cp := m
			return &cp, nil
		}
	}
	return nil, nil
}

func TestGenerateNextItemID_UsesMaxSequenceOnGap(t *testing.T) {
	repo := newStubItemRepo()
	repo.items["ITM-MOT-0001"] = model.Item{ItemID: "ITM-MOT-0001"}
	repo.items["ITM-MOT-0005"] = model.Item{ItemID: "ITM-MOT-0005"}

	svc := NewItemService(repo)
	nextID, err := svc.GenerateNextItemID("MOT")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if nextID != "ITM-MOT-0006" {
		t.Fatalf("expected ITM-MOT-0006, got %s", nextID)
	}
}

func TestUpsertItem_PreservesGivenSellingPriceUpdatedAtOnNewID(t *testing.T) {
	repo := newStubItemRepo()
	svc := NewItemService(repo)

	csvTime := time.Date(2026, 11, 25, 14, 23, 26, 0, time.Local)
	item := &model.Item{
		ItemID:                "ITM-BRD-0002",
		SmallCategoryID:       "BRD",
		ItemName:              "ＦＬＥＸ－ＰＣ　基本ユニット",
		ItemNumber:            "ＮＢ０Ｐ１４Ｒ３－ＡＣ",
		SellingPrice:          6970,
		SellingPriceUpdatedAt: &csvTime,
	}

	if err := svc.UpsertItem(item); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ItemName != "FLEX-PC 基本ユニット" {
		t.Fatalf("unexpected normalized item name: %q", item.ItemName)
	}
	if item.ItemNumber != "NB0P14R3-AC" {
		t.Fatalf("unexpected normalized item number: %q", item.ItemNumber)
	}
	if item.SellingPriceUpdatedAt == nil || !item.SellingPriceUpdatedAt.Equal(csvTime) {
		t.Fatalf("expected SellingPriceUpdatedAt %v, got %v", csvTime, item.SellingPriceUpdatedAt)
	}
}

func TestUpsertItem_SellingPriceUpdatedAtOnlyChangesWhenPriceChanges(t *testing.T) {
	repo := newStubItemRepo()
	svc := NewItemService(repo)

	oldTime := time.Date(2026, 10, 1, 12, 0, 0, 0, time.Local)
	repo.items["ITM-MOT-0001"] = model.Item{
		ItemID:                "ITM-MOT-0001",
		SmallCategoryID:       "MOT",
		ItemName:              "テストモータ",
		ItemNumber:            "MOT-1",
		SellingPrice:          1000,
		SellingPriceUpdatedAt: &oldTime,
	}

	// 売価変更なし
	updateSame := &model.Item{
		ItemID:          "ITM-MOT-0001",
		SmallCategoryID: "MOT",
		ItemName:        "テストモータ",
		ItemNumber:      "MOT-1",
		SellingPrice:    1000,
	}
	if err := svc.UpsertItem(updateSame); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updateSame.SellingPriceUpdatedAt == nil || !updateSame.SellingPriceUpdatedAt.Equal(oldTime) {
		t.Fatalf("expected old SellingPriceUpdatedAt %v, got %v", oldTime, updateSame.SellingPriceUpdatedAt)
	}

	// 売価変更あり
	updateDiff := &model.Item{
		ItemID:          "ITM-MOT-0001",
		SmallCategoryID: "MOT",
		ItemName:        "テストモータ",
		ItemNumber:      "MOT-1",
		SellingPrice:    1500,
	}
	if err := svc.UpsertItem(updateDiff); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updateDiff.SellingPriceUpdatedAt == nil || !updateDiff.SellingPriceUpdatedAt.After(oldTime) {
		t.Fatalf("expected updated SellingPriceUpdatedAt after %v, got %v", oldTime, updateDiff.SellingPriceUpdatedAt)
	}
}

func TestMakerService_PreservesCasingAndUsesMaxMakSequence(t *testing.T) {
	repo := newStubMakerRepo()
	repo.makers["MKR-001"] = model.Maker{MakerID: "MKR-001", MakerName: "富士電機"}
	repo.makers["MKR-035"] = model.Maker{MakerID: "MKR-035", MakerName: "テスト製作所"}

	svc := NewMakerService(repo)
	nextID, err := svc.GenerateNextMakerID()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if nextID != "MKR-036" {
		t.Fatalf("expected MKR-036, got %s", nextID)
	}

	name, err := svc.ValidateAndGetMakerName("　株式会社HOKUYO　")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "株式会社HOKUYO" {
		t.Fatalf("expected preserved maker name '株式会社HOKUYO', got %q", name)
	}
}

func TestUpsertItem_ItemTypeValidationAndDefault(t *testing.T) {
	repo := newStubItemRepo()
	svc := NewItemService(repo)

	item := &model.Item{
		SmallCategoryID: "MOT",
		ItemName:        "デフォルト確認品",
		ItemNumber:      "DEF-1",
	}
	if err := svc.UpsertItem(item); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ItemType != "PARTS" {
		t.Fatalf("expected default item_type PARTS, got %q", item.ItemType)
	}

	serviceItem := &model.Item{
		SmallCategoryID: "MOT",
		ItemType:        "service",
		ItemName:        "保守点検作業",
		ItemNumber:      "SRV-1",
	}
	if err := svc.UpsertItem(serviceItem); err != nil {
		t.Fatalf("unexpected error for service: %v", err)
	}
	if serviceItem.ItemType != "SERVICE" {
		t.Fatalf("expected SERVICE, got %q", serviceItem.ItemType)
	}

	invalidItem := &model.Item{
		SmallCategoryID: "MOT",
		ItemType:        "PARTS(株)",
		ItemName:        "不正タイプ品",
		ItemNumber:      "INV-1",
	}
	if err := svc.UpsertItem(invalidItem); err == nil {
		t.Fatalf("expected error for invalid item_type, got nil")
	}
}

type failingPostSaveGetItemRepo struct {
	*stubItemRepo
	failAfterUpsert bool
}

func (r *failingPostSaveGetItemRepo) GetItemByID(id string) (*model.Item, error) {
	if r.failAfterUpsert {
		return nil, errors.New("read failed after upsert")
	}
	return r.stubItemRepo.GetItemByID(id)
}

func (r *failingPostSaveGetItemRepo) UpsertItem(item *model.Item) error {
	if err := r.stubItemRepo.UpsertItem(item); err != nil {
		return err
	}
	r.failAfterUpsert = true
	return nil
}

func TestUpsertItem_PropagatesPostSaveGetItemByIDError(t *testing.T) {
	repo := &failingPostSaveGetItemRepo{stubItemRepo: newStubItemRepo()}
	svc := NewItemService(repo)

	err := svc.UpsertItem(&model.Item{
		SmallCategoryID: "MOT",
		ItemName:        "再取得エラーテスト",
		ItemNumber:      "ERR-01",
	})
	if err == nil {
		t.Fatalf("expected error from post-save GetItemByID, got nil")
	}
	if !strings.Contains(err.Error(), "保存後の品目再取得エラー") {
		t.Fatalf("expected wrapped context, got %q", err.Error())
	}
	if !strings.Contains(fmt.Sprintf("%+v", err), "item_service.go") {
		t.Fatalf("expected stack trace in %%+v, got:\n%+v", err)
	}
}
