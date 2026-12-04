package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type stubCsvItemService struct {
	items []model.Item
}

func (s *stubCsvItemService) UpsertItem(item *model.Item) error {
	s.items = append(s.items, *item)
	return nil
}
func (s *stubCsvItemService) GetAllItems() ([]model.Item, error) {
	return append([]model.Item(nil), s.items...), nil
}
func (s *stubCsvItemService) GetItemByID(id string) (*model.Item, error) { return nil, nil }
func (s *stubCsvItemService) GetItemByItemNumber(itemNumber string) (*model.Item, error) {
	return nil, nil
}
func (s *stubCsvItemService) GenerateNextItemID(smallCategoryID string) (string, error) {
	return fmt.Sprintf("ITM-%s-%04d", smallCategoryID, len(s.items)+1), nil
}

type stubCsvMakerService struct{}

func (s *stubCsvMakerService) UpsertMaker(maker *model.Maker) error { return nil }
func (s *stubCsvMakerService) GetAllMakers() ([]model.Maker, error) { return nil, nil }
func (s *stubCsvMakerService) GenerateNextMakerID() (string, error) { return "MKR-001", nil }
func (s *stubCsvMakerService) ValidateAndGetMakerName(raw string) (string, error) {
	return raw, nil
}

type stubCsvSupplierService struct {
	validateCalls []string
	supplierItems []model.SupplierItem
	itemPrices    []model.ItemPrice
}

func (s *stubCsvSupplierService) UpsertSupplier(supplier *model.Supplier) error { return nil }
func (s *stubCsvSupplierService) GetAllSuppliers() ([]model.Supplier, error)   { return nil, nil }
func (s *stubCsvSupplierService) GenerateNextSupplierID() (string, error)      { return "SUP-001", nil }
func (s *stubCsvSupplierService) UpsertSupplierItem(si *model.SupplierItem) error {
	s.supplierItems = append(s.supplierItems, *si)
	return nil
}
func (s *stubCsvSupplierService) UpsertSupplierItemOnly(si *model.SupplierItem) error {
	s.supplierItems = append(s.supplierItems, *si)
	return nil
}
func (s *stubCsvSupplierService) GetSupplierItemsBySupplierID(supplierID string) ([]model.SupplierItem, error) {
	return nil, nil
}
func (s *stubCsvSupplierService) GetSupplierItemsByItemID(itemID string) ([]model.SupplierItem, error) {
	return nil, nil
}
func (s *stubCsvSupplierService) AddItemPrice(ip *model.ItemPrice) error {
	s.itemPrices = append(s.itemPrices, *ip)
	return nil
}
func (s *stubCsvSupplierService) UpsertItemPriceFromCSV(ip *model.ItemPrice) error {
	s.itemPrices = append(s.itemPrices, *ip)
	return nil
}
func (s *stubCsvSupplierService) GetPriceHistory(supplierID, itemID string) ([]model.ItemPrice, error) {
	return nil, nil
}
func (s *stubCsvSupplierService) GetAllSupplierItems() ([]model.SupplierItem, error) {
	return nil, nil
}
func (s *stubCsvSupplierService) GetAllItemPrices() ([]model.ItemPrice, error) { return nil, nil }
func (s *stubCsvSupplierService) ValidateAndGetSupplierID(supplierName string) (string, error) {
	s.validateCalls = append(s.validateCalls, supplierName)
	if supplierName == "" {
		return "SUP-001", nil
	}
	return "SUP-002", nil
}

func setupIntegrationCsvHandler(t *testing.T) (*CsvHandler, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}
	if err := db.Exec("PRAGMA foreign_keys = ON;").Error; err != nil {
		t.Fatalf("failed to enable foreign_keys: %v", err)
	}
	if err := db.AutoMigrate(
		&model.Category{},
		&model.SubCategory{},
		&model.SmallCategory{},
		&model.Item{},
		&model.Supplier{},
		&model.SupplierItem{},
		&model.ItemPrice{},
		&model.Employee{},
		&model.PurchaseOrder{},
		&model.PurchaseOrderSite{},
		&model.PurchaseOrderItem{},
		&model.Maker{},
	); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	catSvc := service.NewCategoryService(repository.NewCategoryRepository(db))
	supRepo := repository.NewSupplierRepository(db)
	supSvc := service.NewSupplierService(supRepo)
	empSvc := service.NewEmployeeService(repository.NewEmployeeRepository(db))
	itemRepo := repository.NewItemRepository(db)
	itemSvc := service.NewItemService(itemRepo)
	makerSvc := service.NewMakerService(repository.NewMakerRepository(db))
	poSvc := service.NewPurchaseOrderService(repository.NewPurchaseOrderRepository(db, supRepo), itemRepo)

	h := NewCsvHandler(catSvc, supSvc, empSvc, itemSvc, makerSvc, poSvc)
	h.SetDB(db)
	return h, db
}

func newMultipartUploadRequest(t *testing.T, targetType string, content []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if err := mw.WriteField("type", targetType); err != nil {
		t.Fatalf("WriteField failed: %v", err)
	}
	part, err := mw.CreateFormFile("file", "test.csv")
	if err != nil {
		t.Fatalf("CreateFormFile failed: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("part.Write failed: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("mw.Close failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/csv/import", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func TestImportItems_ExportFormatDoesNotCreateSupplierOrPriceHistory(t *testing.T) {
	itemSvc := &stubCsvItemService{}
	supSvc := &stubCsvSupplierService{}
	h := NewCsvHandler(nil, supSvc, nil, itemSvc, &stubCsvMakerService{}, nil)

	header := []string{
		"item_id", "small_category_id", "item_type", "maker", "item_name",
		"item_number", "notes", "unit", "selling_price", "selling_price_updated_at",
		"reorder_point", "is_asset_managed", "created_at", "updated_at",
	}
	rows := [][]string{
		{
			"ITM-BRD-0001", "BRD", "PARTS", "富士電機", "制御基板",
			"NB0P14R3-AC", "", "個", "6970.00", "2026-11-25 14:23:26",
			"0", "false", "2026-10-08 10:40:30", "2026-11-25 17:11:12",
		},
	}

	if _, err := h.importItems(header, rows); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(supSvc.validateCalls) != 0 {
		t.Fatalf("expected no ValidateAndGetSupplierID calls, got %v", supSvc.validateCalls)
	}
	if len(supSvc.supplierItems) != 0 {
		t.Fatalf("expected no supplierItems registered, got %d", len(supSvc.supplierItems))
	}
	if len(supSvc.itemPrices) != 0 {
		t.Fatalf("expected no itemPrices registered, got %d", len(supSvc.itemPrices))
	}
	if len(itemSvc.items) != 1 || itemSvc.items[0].SellingPrice != 6970 {
		t.Fatalf("expected selling_price 6970 preserved, got %+v", itemSvc.items)
	}
}

func TestImportItems_PurchasePriceColumnCalculatesSellingPriceAndRegistersSupplier(t *testing.T) {
	itemSvc := &stubCsvItemService{}
	supSvc := &stubCsvSupplierService{}
	h := NewCsvHandler(nil, supSvc, nil, itemSvc, &stubCsvMakerService{}, nil)

	header := []string{
		"small_category_id", "maker", "item_name", "item_number",
		"purchase_price", "supplier_name",
	}
	rows := [][]string{
		{"BRD", "富士電機", "基板A", "TYPE-A", "1000", "テスト商事"},
		{"BRD", "富士電機", "基板B", "TYPE-B", "2000", ""},
	}

	if _, err := h.importItems(header, rows); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(supSvc.validateCalls) != 2 || supSvc.validateCalls[0] != "テスト商事" || supSvc.validateCalls[1] != "" {
		t.Fatalf("unexpected ValidateAndGetSupplierID calls: %v", supSvc.validateCalls)
	}
	if len(supSvc.supplierItems) != 2 {
		t.Fatalf("expected 2 supplierItems, got %d", len(supSvc.supplierItems))
	}
	if supSvc.supplierItems[0].SupplierID != "SUP-002" || supSvc.supplierItems[1].SupplierID != "SUP-001" {
		t.Fatalf("unexpected supplier IDs: %+v", supSvc.supplierItems)
	}
	if len(supSvc.itemPrices) != 2 || supSvc.itemPrices[0].PurchasePrice != 1000 || supSvc.itemPrices[1].PurchasePrice != 2000 {
		t.Fatalf("unexpected itemPrices: %+v", supSvc.itemPrices)
	}
	if itemSvc.items[0].SellingPrice != 1700 || itemSvc.items[1].SellingPrice != 3400 {
		t.Fatalf("expected 1.7x selling prices (1700, 3400), got %+v", itemSvc.items)
	}
}

func TestHandleExport_InvalidTypeReturnsBadRequestWithoutBOM(t *testing.T) {
	h, _ := setupIntegrationCsvHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/csv/export?type=unknown_table", nil)
	rec := httptest.NewRecorder()

	h.HandleExport(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d", rec.Code)
	}
	if bytes.HasPrefix(rec.Body.Bytes(), []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatalf("expected no UTF-8 BOM on error response")
	}
}

func TestHandleImport_RejectsNonUTF8AndRollsBackPartialErrors(t *testing.T) {
	h, db := setupIntegrationCsvHandler(t)

	// 1. Shift-JIS バイト列を拒否
	sjisBytes := []byte("category_id,category_name\nCAT-01,\x83e\x83X\x83g\n")
	req := newMultipartUploadRequest(t, "categories", sjisBytes)
	rec := httptest.NewRecorder()
	h.HandleImport(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-UTF8, got %d", rec.Code)
	}

	// 2. 2行目でエラーになるCSVは1行目も含め全件ロールバックされること
	badCSV := []byte("category_id,category_name\nCAT-01,駆動系\nCAT-02,\n")
	req2 := newMultipartUploadRequest(t, "categories", badCSV)
	rec2 := httptest.NewRecorder()
	h.HandleImport(rec2, req2)
	if rec2.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for partial error, got %d", rec2.Code)
	}
	var count int64
	if err := db.Model(&model.Category{}).Count(&count).Error; err != nil {
		t.Fatalf("count failed: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected full rollback (0 rows), got %d", count)
	}
}

func TestIntegration_SupplierItemsAndItemPricesRoundTrip(t *testing.T) {
	h, db := setupIntegrationCsvHandler(t)

	db.Create(&model.Supplier{SupplierID: "SUP-002", SupplierName: "株式会社テスト"})
	db.Create(&model.Item{ItemID: "ITM-BRD-0003", SmallCategoryID: "NOT", ItemType: "PARTS", ItemName: "基板", ItemNumber: "NB2U36R-11", Unit: "個"})

	// 1. supplier_items インポートでは item_prices が自動作成されないこと
	siCSV := []byte("supplier_id,item_id,supplier_item_number,lead_time_days,min_order_qty,packing_unit_qty,is_primary,latest_purchase_price\nSUP-002,ITM-BRD-0003,NB2U36R-11,5,1,1,true,23800.00\n")
	recSI := httptest.NewRecorder()
	h.HandleImport(recSI, newMultipartUploadRequest(t, "supplier_items", siCSV))
	if recSI.Code != http.StatusOK {
		t.Fatalf("supplier_items import failed: %d %s", recSI.Code, recSI.Body.String())
	}
	var priceCount int64
	db.Model(&model.ItemPrice{}).Count(&priceCount)
	if priceCount != 0 {
		t.Fatalf("expected 0 item_prices created by supplier_items import, got %d", priceCount)
	}

	// 2. item_prices で同一価格の複数 price_id 履歴が欠落せず復元されること
	ipCSV := []byte(strings.Join([]string{
		"price_id,supplier_id,item_id,purchase_price,start_date,revision_reason",
		"100,SUP-002,ITM-BRD-0003,23800.00,2026-01-01,初回単価",
		"101,SUP-002,ITM-BRD-0003,23800.00,2026-06-01,同価格再契約",
	}, "\n"))
	recIP := httptest.NewRecorder()
	h.HandleImport(recIP, newMultipartUploadRequest(t, "item_prices", ipCSV))
	if recIP.Code != http.StatusOK {
		t.Fatalf("item_prices import failed: %d %s", recIP.Code, recIP.Body.String())
	}
	db.Model(&model.ItemPrice{}).Count(&priceCount)
	if priceCount != 2 {
		t.Fatalf("expected both price_id=100 and 101 restored, got %d", priceCount)
	}

	// 3. 不正な start_date はエラーになりロールバックされること
	badIPCSV := []byte("price_id,supplier_id,item_id,purchase_price,start_date,revision_reason\n102,SUP-002,ITM-BRD-0003,30000.00,invalid-date,不正日付\n")
	recBadIP := httptest.NewRecorder()
	h.HandleImport(recBadIP, newMultipartUploadRequest(t, "item_prices", badIPCSV))
	if recBadIP.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid start_date, got %d", recBadIP.Code)
	}
}

func TestIntegration_ItemsDuplicateWarningAndPOExportImport(t *testing.T) {
	h, db := setupIntegrationCsvHandler(t)

	db.Create(&model.Category{CategoryID: "CAT-01", CategoryName: "電装"})
	db.Create(&model.SubCategory{SubCategoryID: "SUB-01", CategoryID: "CAT-01", SubCategoryName: "基板"})
	db.Create(&model.SmallCategory{SmallCategoryID: "NOT", SubCategoryID: "SUB-01", SmallCategoryName: "未分類"})
	db.Create(&model.SmallCategory{SmallCategoryID: "BRD", SubCategoryID: "SUB-01", SmallCategoryName: "制御基板"})
	db.Create(&model.Supplier{SupplierID: "SUP-001", SupplierName: "不明"})
	db.Create(&model.Employee{EmployeeID: "EMP-001", EmployeeName: "担当太郎"})
	db.Create(&model.Item{
		ItemID: "ITM-BRD-0001", SmallCategoryID: "BRD", ItemType: "PARTS",
		ItemName: "既存基板", ItemNumber: "COMMON-01", Unit: "個", SellingPrice: 1000,
	})

	// 1. 重複品目はスキップしつつ、型式のみ同じで品名違いの行は新規採番で登録され、warning JSON が返ること
	itemsCSV := []byte(strings.Join([]string{
		"item_id,small_category_id,item_type,maker,item_name,item_number,notes,unit,selling_price",
		",BRD,PARTS,,既存基板,COMMON-01,,個,1000",
		",BRD,PARTS,,別名基板,COMMON-01,,個,2000",
	}, "\n"))
	recItems := httptest.NewRecorder()
	h.HandleImport(recItems, newMultipartUploadRequest(t, "items", itemsCSV))
	if recItems.Code != http.StatusOK {
		t.Fatalf("expected 200 OK with warning JSON, got %d %s", recItems.Code, recItems.Body.String())
	}
	var res csvImportResult
	if err := json.Unmarshal(recItems.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to decode json response: %v", err)
	}
	if res.Status != "warning" || res.ImportedCount != 1 || res.SkippedCount != 1 {
		t.Fatalf("unexpected import result: %+v", res)
	}

	// 存在しない small_category_id はエラーになること
	badCatItemCSV := []byte("item_id,small_category_id,item_name,item_number\n,UNKNOWN,エラー品目,ERR-1\n")
	recBadCat := httptest.NewRecorder()
	h.HandleImport(recBadCat, newMultipartUploadRequest(t, "items", badCatItemCSV))
	if recBadCat.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown small_category_id, got %d", recBadCat.Code)
	}

	// 2. 発注3テーブルの登録 → エクスポートで日時・スナップショットが出力 → updated_at 空欄で再インポートしてもゼロ値化しないこと
	createdTime := time.Date(2026, 11, 20, 10, 0, 0, 0, time.Local)
	updatedTime := time.Date(2026, 11, 21, 15, 30, 0, 0, time.Local)
	db.Create(&model.PurchaseOrder{
		OrderID: 10, OrderDate: "2026-11-20", SupplierID: "SUP-001", EmployeeID: "EMP-001",
		Status: "ORDERED", CreatedAt: createdTime, UpdatedAt: updatedTime,
	})
	db.Create(&model.PurchaseOrderSite{
		OrderSiteID: 20, OrderID: 10, SiteName: "テスト現場", AssignedEmployeeID: "EMP-001",
		CreatedAt: createdTime, UpdatedAt: updatedTime,
	})
	siteID := 20
	db.Create(&model.PurchaseOrderItem{
		OrderItemID: 30, OrderID: 10, OrderSiteID: &siteID, ItemID: "ITM-BRD-0001",
		Quantity: 2, UnitPrice: 500, Maker: "富士電機", ItemName: "スナップ品名", ItemNumber: "SNAP-01", Unit: "台",
		CreatedAt: createdTime, UpdatedAt: updatedTime,
	})

	// sites エクスポート確認
	recSitesExp := httptest.NewRecorder()
	h.HandleExport(recSitesExp, httptest.NewRequest(http.MethodGet, "/api/csv/export?type=purchase_order_sites", nil))
	if recSitesExp.Code != http.StatusOK || !strings.Contains(recSitesExp.Body.String(), "2026-11-20 10:00:00") {
		t.Fatalf("expected created_at in exported sites CSV, got %d %s", recSitesExp.Code, recSitesExp.Body.String())
	}

	// items エクスポート確認
	recItemsExp := httptest.NewRecorder()
	h.HandleExport(recItemsExp, httptest.NewRequest(http.MethodGet, "/api/csv/export?type=purchase_order_items", nil))
	if recItemsExp.Code != http.StatusOK || !strings.Contains(recItemsExp.Body.String(), "スナップ品名") || !strings.Contains(recItemsExp.Body.String(), "2026-11-21 15:30:00") {
		t.Fatalf("expected snapshot & updated_at in exported PO items CSV, got %d %s", recItemsExp.Code, recItemsExp.Body.String())
	}

	// updated_at 空欄で PO 明細を再インポートしてもゼロ年 (0001年) にならず、スナップショットも更新されること
	poiImportCSV := []byte("order_item_id,order_id,order_site_id,item_id,quantity,unit_price,shipping_fee,received_at,shipped_at,item_notes,created_at,updated_at,maker,item_name,item_number,unit\n30,10,20,ITM-BRD-0001,3,550,0,,,,2026-11-20 10:00:00,,新メーカー,新スナップ品名,SNAP-02,台\n")
	recPOIImp := httptest.NewRecorder()
	h.HandleImport(recPOIImp, newMultipartUploadRequest(t, "purchase_order_items", poiImportCSV))
	if recPOIImp.Code != http.StatusOK {
		t.Fatalf("PO items re-import failed: %d %s", recPOIImp.Code, recPOIImp.Body.String())
	}
	var updatedPOI model.PurchaseOrderItem
	db.First(&updatedPOI, 30)
	if updatedPOI.UpdatedAt.Year() < 2020 || updatedPOI.ItemName != "新スナップ品名" || updatedPOI.Quantity != 3 {
		t.Fatalf("unexpected updated PO item: %+v", updatedPOI)
	}
}
