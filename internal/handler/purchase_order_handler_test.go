package handler

import (
	"bytes"
	"encoding/json"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func setupPOHandlerTest(t *testing.T) *PurchaseOrderHandler {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	if err := db.AutoMigrate(
		&model.Category{},
		&model.SubCategory{},
		&model.SmallCategory{},
		&model.Maker{},
		&model.Item{},
		&model.Supplier{},
		&model.SupplierItem{},
		&model.ItemPrice{},
		&model.Employee{},
		&model.PurchaseOrder{},
		&model.PurchaseOrderSite{},
		&model.PurchaseOrderItem{},
	); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	db.Create(&model.SmallCategory{SmallCategoryID: "NOT", SmallCategoryName: "未分類"})
	db.Create(&model.SmallCategory{SmallCategoryID: "MOT", SmallCategoryName: "モータ"})
	db.Create(&model.Supplier{SupplierID: "SUP-001", SupplierName: "仕入先A"})
	db.Create(&model.Employee{EmployeeID: "EMP-001", EmployeeName: "担当A"})
	db.Create(&model.Item{ItemID: "ITM-MOT-0001", SmallCategoryID: "MOT", ItemType: "PARTS", Maker: "富士電機", ItemName: "モータ", ItemNumber: "M-1", Unit: "台"})

	supplierRepo := repository.NewSupplierRepository(db)
	itemRepo := repository.NewItemRepository(db)
	makerRepo := repository.NewMakerRepository(db)
	poRepo := repository.NewPurchaseOrderRepository(db, supplierRepo)
	poSvc := service.NewPurchaseOrderService(poRepo, itemRepo)
	poSvc.SetMasterServices(
		service.NewSupplierService(supplierRepo),
		service.NewMakerService(makerRepo),
		service.NewItemService(itemRepo),
	)
	return NewPurchaseOrderHandler(poSvc)
}

func TestPurchaseOrderHandler_EmptyArrayAndStatusCodes(t *testing.T) {
	h := setupPOHandlerTest(t)

	// 1. 空一覧が null ではなく [] を返すこと
	req := httptest.NewRequest(http.MethodGet, "/api/purchase-orders", nil)
	rec := httptest.NewRecorder()
	h.GetAllOrders(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if got := bytes.TrimSpace(rec.Body.Bytes()); string(got) != "[]" {
		t.Fatalf("expected [], got %s", string(got))
	}

	// 2. バリデーションエラー時は 400 Bad Request を返すこと
	badReq := httptest.NewRequest(http.MethodPost, "/api/purchase-orders", bytes.NewBufferString(`{"supplier_id":"","employee_id":"EMP-001"}`))
	badRec := httptest.NewRecorder()
	h.CreateOrder(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", badRec.Code, badRec.Body.String())
	}

	// 3. 正常登録時は 201 Created、入荷確定時は 200、二重入荷時は 409 Conflict
	createBody := `{
		"order_date": "2026-12-01",
		"supplier_id": "SUP-001",
		"employee_id": "EMP-001",
		"sites": [{"site_name": "現場1", "items": [{"item_id": "ITM-MOT-0001", "quantity": 1, "unit_price": 1000}]}]
	}`
	createReq := httptest.NewRequest(http.MethodPost, "/api/purchase-orders", bytes.NewBufferString(createBody))
	createRec := httptest.NewRecorder()
	h.CreateOrder(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (%s)", createRec.Code, createRec.Body.String())
	}

	var created model.PurchaseOrder
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to decode created order: %v", err)
	}
	itemID := created.Sites[0].Items[0].OrderItemID

	receiveURL := "/api/purchase-orders/1/items/1/receive"
	recvReq := httptest.NewRequest(http.MethodPost, receiveURL, bytes.NewBufferString(`{"warehouse_id":"WH-001","employee_id":"EMP-001"}`))
	recvRec := httptest.NewRecorder()
	h.HandleOrderByID(recvRec, recvReq)
	if recvRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on receive (item %d), got %d (%s)", itemID, recvRec.Code, recvRec.Body.String())
	}

	recvAgainReq := httptest.NewRequest(http.MethodPost, receiveURL, bytes.NewBufferString(`{"warehouse_id":"WH-001","employee_id":"EMP-001"}`))
	recvAgainRec := httptest.NewRecorder()
	h.HandleOrderByID(recvAgainRec, recvAgainReq)
	if recvAgainRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate receive, got %d (%s)", recvAgainRec.Code, recvAgainRec.Body.String())
	}

	// 4. 存在しない発注IDは 404 Not Found
	notFoundReq := httptest.NewRequest(http.MethodGet, "/api/purchase-orders/999", nil)
	notFoundRec := httptest.NewRecorder()
	h.HandleOrderByID(notFoundRec, notFoundReq)
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", notFoundRec.Code)
	}

	// 5. 統合登録 + 明細更新 + キャンセルのHTTPエンドポイント検証
	intBody := `{
		"order_date": "2026-12-01",
		"supplier_id": "__NEW__",
		"new_supplier_name": "統合ハンドラ仕入先",
		"employee_id": "EMP-001",
		"sites": [{"site_name": "現場A", "items": [{"item_id": "ITM-MOT-0001", "quantity": 1, "unit_price": 1200, "shipping_fee": 300}]}]
	}`
	intReq := httptest.NewRequest(http.MethodPost, "/api/purchase-orders/integrated", bytes.NewBufferString(intBody))
	intRec := httptest.NewRecorder()
	h.CreateIntegratedOrder(intRec, intReq)
	if intRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on integrated create, got %d (%s)", intRec.Code, intRec.Body.String())
	}

	putBody := `{
		"order_date": "2026-12-02",
		"notes": "ハンドラ更新",
		"sites": [{"site_name": "現場A", "items": [{"item_id": "ITM-MOT-0001", "quantity": 2, "unit_price": 1500, "shipping_fee": 400}]}]
	}`
	putReq := httptest.NewRequest(http.MethodPut, "/api/purchase-orders/2", bytes.NewBufferString(putBody))
	putRec := httptest.NewRecorder()
	h.HandleOrderByID(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT order, got %d (%s)", putRec.Code, putRec.Body.String())
	}

	cancelReq := httptest.NewRequest(http.MethodPost, "/api/purchase-orders/2/cancel", nil)
	cancelRec := httptest.NewRecorder()
	h.HandleOrderByID(cancelRec, cancelReq)
	if cancelRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on cancel, got %d (%s)", cancelRec.Code, cancelRec.Body.String())
	}
}
