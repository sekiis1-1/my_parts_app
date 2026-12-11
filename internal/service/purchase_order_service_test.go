package service

import (
	"errors"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func setupPOServiceTest(t *testing.T) (PurchaseOrderService, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open sqlite memory db: %v", err)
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
		t.Fatalf("failed to migrate test schema: %v", err)
	}

	// テスト用マスタデータ投入
	db.Create(&model.SmallCategory{SmallCategoryID: "NOT", SmallCategoryName: "未分類"})
	db.Create(&model.SmallCategory{SmallCategoryID: "MOT", SmallCategoryName: "モータ"})
	db.Create(&model.SmallCategory{SmallCategoryID: "RLY", SmallCategoryName: "リレー"})
	db.Create(&model.Maker{MakerID: "MKR-001", MakerName: "富士電機"})
	db.Create(&model.Maker{MakerID: "MKR-002", MakerName: "オムロン"})
	db.Create(&model.Supplier{SupplierID: "SUP-001", SupplierName: "テスト仕入先A"})
	db.Create(&model.Supplier{SupplierID: "SUP-002", SupplierName: "テスト仕入先B"})
	db.Create(&model.Employee{EmployeeID: "EMP-001", EmployeeName: "担当太郎"})
	db.Create(&model.Employee{EmployeeID: "EMP-002", EmployeeName: "現場花子"})
	db.Create(&model.Item{
		ItemID:          "ITM-MOT-0001",
		SmallCategoryID: "MOT",
		ItemType:        "PARTS",
		Maker:           "富士電機",
		ItemName:        "標準モータ",
		ItemNumber:      "FM-100",
		Unit:            "台",
	})
	db.Create(&model.Item{
		ItemID:          "ITM-RLY-0001",
		SmallCategoryID: "RLY",
		ItemType:        "PARTS",
		Maker:           "オムロン",
		ItemName:        "リレー",
		ItemNumber:      "MY2N",
		Unit:            "個",
	})
	// 既存取扱設定（is_primary=true が上書きされないことも検証する）
	db.Create(&model.SupplierItem{
		SupplierID:     "SUP-002",
		ItemID:         "ITM-RLY-0001",
		MinOrderQty:    5,
		PackingUnitQty: 5,
		IsPrimary:      true,
	})

	supplierRepo := repository.NewSupplierRepository(db)
	itemRepo := repository.NewItemRepository(db)
	makerRepo := repository.NewMakerRepository(db)
	poRepo := repository.NewPurchaseOrderRepository(db, supplierRepo)
	poSvc := NewPurchaseOrderService(poRepo, itemRepo)
	poSvc.SetMasterServices(
		NewSupplierService(supplierRepo),
		NewMakerService(makerRepo),
		NewItemService(itemRepo),
	)
	return poSvc, db
}

func TestCreateOrder_PopulatesSnapshotsAndPriceHistory(t *testing.T) {
	svc, db := setupPOServiceTest(t)

	order := &model.PurchaseOrder{
		OrderDate:  "2026/12/01",
		SupplierID: "ＳＵＰ－００１",
		EmployeeID: "ＥＭＰ－００１",
		Notes:      " テスト備考 ",
		Sites: []model.PurchaseOrderSite{
			{
				SiteName:           "○○ビル（１号機）",
				AssignedEmployeeID: "ＥＭＰ－００２",
				Items: []model.PurchaseOrderItem{
					{
						ItemID:      "ＩＴＭ－ＭＯＴ－０００１",
						Quantity:    2,
						UnitPrice:   15000,
						ShippingFee: 500,
						ItemNotes:   " 明細備考 ",
					},
				},
			},
		},
	}

	if err := svc.CreateOrder(order); err != nil {
		t.Fatalf("CreateOrder failed: %v", err)
	}
	if order.OrderID <= 0 {
		t.Fatalf("expected OrderID > 0, got %d", order.OrderID)
	}
	if order.OrderDate != "2026-12-01" {
		t.Fatalf("expected normalized OrderDate 2026-12-01, got %q", order.OrderDate)
	}
	if order.ShippingFee != 500 {
		t.Fatalf("expected ShippingFee 500, got %v", order.ShippingFee)
	}

	// 品目マスタ更新後も発注明細のスナップショットが保持されていること
	db.Model(&model.Item{}).Where("item_id = ?", "ITM-MOT-0001").Update("item_name", "変更後モータ")

	fetched, err := svc.GetOrderByID(order.OrderID)
	if err != nil {
		t.Fatalf("GetOrderByID failed: %v", err)
	}
	if fetched == nil || len(fetched.Sites) != 1 || len(fetched.Sites[0].Items) != 1 {
		t.Fatalf("unexpected fetched order structure: %+v", fetched)
	}
	gotItem := fetched.Sites[0].Items[0]
	if gotItem.ItemName != "標準モータ" || gotItem.Maker != "富士電機" || gotItem.ItemNumber != "FM-100" || gotItem.Unit != "台" {
		t.Fatalf("expected preserved snapshot, got %+v", gotItem)
	}

	// 単価履歴が作成されていること
	var priceCount int64
	db.Model(&model.ItemPrice{}).Where("supplier_id = ? AND item_id = ?", "SUP-001", "ITM-MOT-0001").Count(&priceCount)
	if priceCount != 1 {
		t.Fatalf("expected 1 item_price record, got %d", priceCount)
	}

	// 未紐付けだった仕入先・品目が supplier_items へ自動登録されていること
	var si model.SupplierItem
	if err := db.Where("supplier_id = ? AND item_id = ?", "SUP-001", "ITM-MOT-0001").First(&si).Error; err != nil {
		t.Fatalf("expected auto-linked supplier_item for SUP-001 / ITM-MOT-0001: %v", err)
	}
}

func TestCreateOrder_ValidationErrors(t *testing.T) {
	svc, _ := setupPOServiceTest(t)

	cases := []struct {
		name  string
		order *model.PurchaseOrder
	}{
		{
			name: "missing item_id",
			order: &model.PurchaseOrder{
				OrderDate:  "2026-12-01",
				SupplierID: "SUP-001",
				EmployeeID: "EMP-001",
				Sites: []model.PurchaseOrderSite{{
					Items: []model.PurchaseOrderItem{{ItemID: "", Quantity: 1, UnitPrice: 100}},
				}},
			},
		},
		{
			name: "non-positive quantity",
			order: &model.PurchaseOrder{
				OrderDate:  "2026-12-01",
				SupplierID: "SUP-001",
				EmployeeID: "EMP-001",
				Sites: []model.PurchaseOrderSite{{
					Items: []model.PurchaseOrderItem{{ItemID: "ITM-MOT-0001", Quantity: 0, UnitPrice: 100}},
				}},
			},
		},
		{
			name: "zero unit_price",
			order: &model.PurchaseOrder{
				OrderDate:  "2026-12-01",
				SupplierID: "SUP-001",
				EmployeeID: "EMP-001",
				Sites: []model.PurchaseOrderSite{{
					Items: []model.PurchaseOrderItem{{ItemID: "ITM-MOT-0001", Quantity: 1, UnitPrice: 0}},
				}},
			},
		},
		{
			name: "manual header shipping_fee forbidden",
			order: &model.PurchaseOrder{
				OrderDate:   "2026-12-01",
				SupplierID:  "SUP-001",
				EmployeeID:  "EMP-001",
				ShippingFee: 500,
				Sites: []model.PurchaseOrderSite{{
					Items: []model.PurchaseOrderItem{{ItemID: "ITM-MOT-0001", Quantity: 1, UnitPrice: 100, ShippingFee: 500}},
				}},
			},
		},
		{
			name: "negative unit_price",
			order: &model.PurchaseOrder{
				OrderDate:  "2026-12-01",
				SupplierID: "SUP-001",
				EmployeeID: "EMP-001",
				Sites: []model.PurchaseOrderSite{{
					Items: []model.PurchaseOrderItem{{ItemID: "ITM-MOT-0001", Quantity: 1, UnitPrice: -10}},
				}},
			},
		},
		{
			name: "invalid order_date",
			order: &model.PurchaseOrder{
				OrderDate:  "not-a-date",
				SupplierID: "SUP-001",
				EmployeeID: "EMP-001",
				Sites: []model.PurchaseOrderSite{{
					Items: []model.PurchaseOrderItem{{ItemID: "ITM-MOT-0001", Quantity: 1, UnitPrice: 100}},
				}},
			},
		},
		{
			name: "unknown item_id",
			order: &model.PurchaseOrder{
				OrderDate:  "2026-12-01",
				SupplierID: "SUP-001",
				EmployeeID: "EMP-001",
				Sites: []model.PurchaseOrderSite{{
					Items: []model.PurchaseOrderItem{{ItemID: "ITM-NOT-9999", Quantity: 1, UnitPrice: 100}},
				}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := svc.CreateOrder(tc.order)
			if !errors.Is(err, ErrInvalidPurchaseOrderInput) {
				t.Fatalf("expected ErrInvalidPurchaseOrderInput, got %v", err)
			}
		})
	}
}

func TestCreateBulkOrders_GroupsNormalizedSuppliersInOrder(t *testing.T) {
	svc, _ := setupPOServiceTest(t)

	created, err := svc.CreateBulkOrders(&model.BulkCreatePurchaseOrderInput{
		OrderDate:  "2026-12-01",
		EmployeeID: "EMP-001",
		SiteName:   "テスト現場",
		Items: []model.BulkCreatePurchaseItemInput{
			{SupplierID: "SUP-002", ItemID: "ITM-RLY-0001", Quantity: 3, UnitPrice: 1200, ShippingFee: 300},
			{SupplierID: "SUP-001", ItemID: "ITM-MOT-0001", Quantity: 1, UnitPrice: 15000, ShippingFee: 500},
			{SupplierID: "ＳＵＰ－００２", ItemID: "ITM-MOT-0001", Quantity: 2, UnitPrice: 14500, ShippingFee: 200},
		},
	})
	if err != nil {
		t.Fatalf("CreateBulkOrders failed: %v", err)
	}
	if len(created) != 2 {
		t.Fatalf("expected 2 grouped orders, got %d", len(created))
	}
	if created[0].SupplierID != "SUP-002" || created[0].ShippingFee != 500 {
		t.Fatalf("unexpected first grouped order: %+v", created[0])
	}
	if created[1].SupplierID != "SUP-001" || created[1].ShippingFee != 500 {
		t.Fatalf("unexpected second grouped order: %+v", created[1])
	}
}

func TestReceiveOrderItem_StatusTransitionsAndGuards(t *testing.T) {
	svc, db := setupPOServiceTest(t)

	order := &model.PurchaseOrder{
		OrderDate:  "2026-12-01",
		SupplierID: "SUP-001",
		EmployeeID: "EMP-001",
		Sites: []model.PurchaseOrderSite{
			{
				SiteName: "現場A",
				Items: []model.PurchaseOrderItem{
					{ItemID: "ITM-MOT-0001", Quantity: 1, UnitPrice: 1000},
					{ItemID: "ITM-RLY-0001", Quantity: 2, UnitPrice: 500},
				},
			},
		},
	}
	if err := svc.CreateOrder(order); err != nil {
		t.Fatalf("CreateOrder failed: %v", err)
	}

	item1ID := order.Sites[0].Items[0].OrderItemID
	item2ID := order.Sites[0].Items[1].OrderItemID

	// 1件目入荷 -> PARTIAL
	if err := svc.ReceiveOrderItem(order.OrderID, item1ID, "WH-001", "EMP-001"); err != nil {
		t.Fatalf("ReceiveOrderItem 1 failed: %v", err)
	}
	got, _ := svc.GetOrderByID(order.OrderID)
	if got.Status != "PARTIAL" {
		t.Fatalf("expected PARTIAL, got %s", got.Status)
	}

	// 二重入荷は Conflict エラー
	err := svc.ReceiveOrderItem(order.OrderID, item1ID, "WH-001", "EMP-001")
	if !errors.Is(err, ErrPurchaseOrderConflict) {
		t.Fatalf("expected ErrPurchaseOrderConflict on duplicate receive, got %v", err)
	}

	// 2件目入荷 -> RECEIVED
	if err := svc.ReceiveOrderItem(order.OrderID, item2ID, "WH-001", "EMP-001"); err != nil {
		t.Fatalf("ReceiveOrderItem 2 failed: %v", err)
	}
	got, _ = svc.GetOrderByID(order.OrderID)
	if got.Status != "RECEIVED" {
		t.Fatalf("expected RECEIVED, got %s", got.Status)
	}

	// キャンセル済み発注は入荷不可
	cancelled := &model.PurchaseOrder{
		OrderDate:  time.Now().Format("2006-01-02"),
		SupplierID: "SUP-001",
		EmployeeID: "EMP-001",
		Status:     "CANCELLED",
		Sites: []model.PurchaseOrderSite{
			{Items: []model.PurchaseOrderItem{{ItemID: "ITM-MOT-0001", Quantity: 1, UnitPrice: 1000}}},
		},
	}
	if err := svc.CreateOrder(cancelled); err != nil {
		t.Fatalf("CreateOrder cancelled failed: %v", err)
	}
	err = svc.ReceiveOrderItem(cancelled.OrderID, cancelled.Sites[0].Items[0].OrderItemID, "", "")
	if !errors.Is(err, ErrPurchaseOrderConflict) {
		t.Fatalf("expected ErrPurchaseOrderConflict for cancelled order, got %v", err)
	}

	// 空一覧が nil ではなく空スライスを返すこと
	var count int64
	db.Model(&model.PurchaseOrder{}).Count(&count)
	if count != 2 {
		t.Fatalf("expected 2 orders in db, got %d", count)
	}
}

func TestCreateIntegratedOrder_AtomicCommitAndFullRollback(t *testing.T) {
	svc, db := setupPOServiceTest(t)

	// 1. 途中で失敗するリクエストは、先に処理した新規仕入先・新規メーカー・新規品目も含めて全ロールバックされること
	_, err := svc.CreateIntegratedOrder(&model.IntegratedCreatePurchaseOrderInput{
		OrderDate:       "2026-12-01",
		SupplierID:      "__NEW__",
		NewSupplierName: "新規統合テスト商事",
		EmployeeID:      "EMP-001",
		Sites: []model.IntegratedOrderSiteInput{
			{
				SiteName: "現場X",
				Items: []model.IntegratedOrderItemInput{
					{
						NewItem: &model.InlineNewItemInput{
							Maker:      "新規テストメーカー",
							IsNewMaker: true,
							ItemName:   "新規テストパーツ",
							ItemNumber: "NTP-01",
						},
						Quantity:    1,
						UnitPrice:   1000,
						ShippingFee: 200,
					},
					{
						// 2行目が単価0円でエラー -> 1行目の新規品目・メーカー・新規仕入先もすべてロールバック対象
						ItemID:      "ITM-MOT-0001",
						Quantity:    1,
						UnitPrice:   0,
						ShippingFee: 0,
					},
				},
			},
		},
	})
	if !errors.Is(err, ErrInvalidPurchaseOrderInput) {
		t.Fatalf("expected ErrInvalidPurchaseOrderInput on invalid row 2, got %v", err)
	}

	var supCount, makerCount, itemCount, poCount int64
	db.Model(&model.Supplier{}).Count(&supCount)
	db.Model(&model.Maker{}).Count(&makerCount)
	db.Model(&model.Item{}).Count(&itemCount)
	db.Model(&model.PurchaseOrder{}).Count(&poCount)
	if supCount != 2 || makerCount != 2 || itemCount != 2 || poCount != 0 {
		t.Fatalf("expected full rollback (sup=2,maker=2,item=2,po=0), got sup=%d,maker=%d,item=%d,po=%d", supCount, makerCount, itemCount, poCount)
	}

	// 2. 正常時は新規仕入先・新規メーカー・新規品目・取扱設定・単価・発注がすべて1トランザクションで登録されること
	created, err := svc.CreateIntegratedOrder(&model.IntegratedCreatePurchaseOrderInput{
		OrderDate:       "2026-12-01",
		SupplierID:      "__NEW__",
		NewSupplierName: "新規統合テスト商事",
		EmployeeID:      "EMP-001",
		Sites: []model.IntegratedOrderSiteInput{
			{
				SiteName: "現場X",
				Items: []model.IntegratedOrderItemInput{
					{
						NewItem: &model.InlineNewItemInput{
							Maker:      "新規テストメーカー",
							IsNewMaker: true,
							ItemName:   "新規テストパーツ",
							ItemNumber: "NTP-01",
						},
						Quantity:    2,
						UnitPrice:   1500,
						ShippingFee: 300,
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateIntegratedOrder failed: %v", err)
	}
	if created == nil || created.SupplierID != "SUP-003" || created.ShippingFee != 300 {
		t.Fatalf("unexpected created order: %+v", created)
	}
	db.Model(&model.Supplier{}).Count(&supCount)
	db.Model(&model.Maker{}).Count(&makerCount)
	db.Model(&model.Item{}).Count(&itemCount)
	if supCount != 3 || makerCount != 3 || itemCount != 3 {
		t.Fatalf("expected committed counts (3,3,3), got sup=%d,maker=%d,item=%d", supCount, makerCount, itemCount)
	}
}

func TestUpdateOrderAndCancelOrder(t *testing.T) {
	svc, db := setupPOServiceTest(t)

	order := &model.PurchaseOrder{
		OrderDate:  "2026-12-01",
		SupplierID: "SUP-002",
		EmployeeID: "EMP-001",
		Notes:      "初期備考",
		Sites: []model.PurchaseOrderSite{
			{
				SiteName: "現場1",
				Items: []model.PurchaseOrderItem{
					{ItemID: "ITM-RLY-0001", Quantity: 2, UnitPrice: 500, ShippingFee: 100, ItemNotes: "A"},
					{ItemID: "ITM-MOT-0001", Quantity: 1, UnitPrice: 12000, ShippingFee: 400, ItemNotes: "B"},
				},
			},
		},
	}
	if err := svc.CreateOrder(order); err != nil {
		t.Fatalf("CreateOrder failed: %v", err)
	}

	// 既存 supplier_items の設定（is_primary=true, min_order_qty=5）が上書きされていないこと
	var existingSI model.SupplierItem
	if err := db.Where("supplier_id = ? AND item_id = ?", "SUP-002", "ITM-RLY-0001").First(&existingSI).Error; err != nil {
		t.Fatalf("failed to load supplier_item: %v", err)
	}
	if !existingSI.IsPrimary || existingSI.MinOrderQty != 5 {
		t.Fatalf("expected existing supplier_item preserved, got %+v", existingSI)
	}

	// 1件目を入荷して PARTIAL にする
	item1ID := order.Sites[0].Items[0].OrderItemID
	item2ID := order.Sites[0].Items[1].OrderItemID
	if err := svc.ReceiveOrderItem(order.OrderID, item1ID, "WH-001", "EMP-001"); err != nil {
		t.Fatalf("ReceiveOrderItem failed: %v", err)
	}

	// PARTIAL 発注はキャンセル不可
	if err := svc.CancelOrder(order.OrderID); !errors.Is(err, ErrPurchaseOrderConflict) {
		t.Fatalf("expected ErrPurchaseOrderConflict cancelling partial order, got %v", err)
	}

	// 未入荷明細2の数量・単価・送料を更新（入荷済明細1は備考のみ変更）
	updated, err := svc.UpdateOrder(order.OrderID, &model.PurchaseOrder{
		OrderDate: "2026-12-02",
		Notes:     "更新後備考",
		Sites: []model.PurchaseOrderSite{
			{
				OrderSiteID: order.Sites[0].OrderSiteID,
				SiteName:    "現場1改",
				Items: []model.PurchaseOrderItem{
					{OrderItemID: item1ID, ItemID: "ITM-RLY-0001", Quantity: 2, UnitPrice: 500, ShippingFee: 100, ItemNotes: "A更新"},
					{OrderItemID: item2ID, ItemID: "ITM-MOT-0001", Quantity: 3, UnitPrice: 13000, ShippingFee: 600, ItemNotes: "B更新"},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("UpdateOrder failed: %v", err)
	}
	if updated.ShippingFee != 700 || updated.Notes != "更新後備考" || updated.Sites[0].Items[1].Quantity != 3 {
		t.Fatalf("unexpected updated order: %+v", updated)
	}

	// 別発注を作成し、未入荷状態ならキャンセルできること
	cancelTarget := &model.PurchaseOrder{
		OrderDate:  "2026-12-02",
		SupplierID: "SUP-001",
		EmployeeID: "EMP-001",
		Sites: []model.PurchaseOrderSite{
			{Items: []model.PurchaseOrderItem{{ItemID: "ITM-MOT-0001", Quantity: 1, UnitPrice: 1000}}},
		},
	}
	if err := svc.CreateOrder(cancelTarget); err != nil {
		t.Fatalf("CreateOrder cancelTarget failed: %v", err)
	}
	if err := svc.CancelOrder(cancelTarget.OrderID); err != nil {
		t.Fatalf("CancelOrder failed: %v", err)
	}
	gotCancelled, _ := svc.GetOrderByID(cancelTarget.OrderID)
	if gotCancelled.Status != "CANCELLED" {
		t.Fatalf("expected CANCELLED, got %s", gotCancelled.Status)
	}
}
