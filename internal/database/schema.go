package database

import (
	"fmt"
	"my_parts_app/internal/model"
	"time"

	"gorm.io/gorm/clause"
)

// InitSchema はテーブル生成と初期シードデータ投入を行います
func InitSchema() error {
	// 外部キー制約の有効化
	if err := DB.Exec("PRAGMA foreign_keys = ON;").Error; err != nil {
		return fmt.Errorf("外部キー有効化エラー: %w", err)
	}

	// GORM による全テーブルの自動生成・更新 (AutoMigrate)
	err := DB.AutoMigrate(
		&model.Category{},
		&model.SubCategory{},
		&model.SmallCategory{},
		&model.Item{},
		&model.Supplier{},
		&model.SupplierItem{},
		&model.ItemPrice{},
		// &model.Warehouse{},
		&model.Employee{},
		// &model.Stock{},
		// &model.StockTransaction{},
		// &model.ManagedAsset{},
		&model.PurchaseOrder{},
		&model.PurchaseOrderItem{},
		&model.Maker{},
	)
	if err != nil {
		return fmt.Errorf("AutoMigrate スキーマ作成失敗: %w", err)
	}

	// シードデータの投入
	if err := SeedInitialData(); err != nil {
		return fmt.Errorf("初期データ投入失敗: %w", err)
	}

	fmt.Println("GORM AutoMigrate および初期データの投入が完了しました")
	return nil
}

// SeedInitialData は重複を避けて安全に初期データを投入します
func SeedInitialData() error {
	// 日時文字列のパース用ヘルパー関数
	parseDate := func(s string) time.Time {
		t, _ := time.Parse("2006-01-02", s)
		return t
	}
	// parseDateTime := func(s string) time.Time {
	// 	t, _ := time.Parse("2006-01-02 15:04:05", s)
	// 	return t
	// }

	// 1. 大分類 (categories)
	categories := []model.Category{
		{CategoryID: "CAT-01", CategoryName: "駆動・懸架系"},
		{CategoryID: "CAT-02", CategoryName: "制御・電装系"},
	}
	if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&categories).Error; err != nil {
		return fmt.Errorf("categories seed failed: %w", err)
	}

	// 2. 中分類 (sub_categories)
	subCategories := []model.SubCategory{
		{SubCategoryID: "SUB-0101", CategoryID: "CAT-01", SubCategoryName: "巻上・駆動装置"},
		{SubCategoryID: "SUB-0201", CategoryID: "CAT-02", SubCategoryName: "制御盤・電源"},
	}
	if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&subCategories).Error; err != nil {
		return fmt.Errorf("sub_categories seed failed: %w", err)
	}

	// 3. 小分類 (small_categories)
	smallCategories := []model.SmallCategory{
		{SmallCategoryID: "MOT", SubCategoryID: "SUB-0101", SmallCategoryName: "モータ・駆動部", SortNum: 10, Notes: "巻上用モータ、エンコーダ、冷却ファン"},
		{SmallCategoryID: "RLY", SubCategoryID: "SUB-0201", SmallCategoryName: "リレー・開閉器", SortNum: 120, Notes: "電磁開閉器、リレー、コンタクタ、サーマル"},
	}
	if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&smallCategories).Error; err != nil {
		return fmt.Errorf("small_categories seed failed: %w", err)
	}

	// 4. 品目 (items)
	t1 := parseDate("2026-07-01")
	t2 := parseDate("2026-05-13")
	items := []model.Item{
		{
			ItemID:                "ITM-MOT-0001",
			SmallCategoryID:       "MOT",
			ItemType:              "PARTS",
			Maker:                 "三栄製作所",
			ItemName:              "巻上機 SKシリーズ SK50-2",
			ItemNumber:            "SK50-2",
			Notes:                 "0.4kw 50Hz 20-25m/min ソラセ車:有",
			Unit:                  "機",
			SellingPrice:          178000,
			SellingPriceUpdatedAt: &t1,
			ReorderPoint:          0,
			IsAssetManaged:        false,
		},
		{
			ItemID:                "ITM-RLY-0001",
			SmallCategoryID:       "RLY",
			ItemType:              "PARTS",
			Maker:                 "富士電機",
			ItemName:              "新SCシリーズ 標準形補助継電器 SH-4",
			ItemNumber:            "SH-4 ｺｲﾙAC100V 4A",
			Notes:                 "定格AC100V 4a接点",
			Unit:                  "個",
			SellingPrice:          10740,
			SellingPriceUpdatedAt: &t2,
			ReorderPoint:          0,
			IsAssetManaged:        false,
		},
	}
	if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&items).Error; err != nil {
		return fmt.Errorf("items seed failed: %w", err)
	}

	// 5. 仕入先 (suppliers)
	suppliers := []model.Supplier{
		{SupplierID: "SUP-002", SupplierName: "株式会社ジャスター機器", ContactPerson: "渡邉信", Phone: "06-6451-6811", Email: "watanabe＠juster.co.jp", Notes: "メイン取引先"},
		{SupplierID: "SUP-003", SupplierName: "株式会社三栄製作所", ContactPerson: "", Phone: "0296-73-4888", Email: "", Notes: "メイン取引先"},
	}
	if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&suppliers).Error; err != nil {
		return fmt.Errorf("suppliers seed failed: %w", err)
	}

	// 6. 取扱品目 (supplier_items)
	supplierItems := []model.SupplierItem{
		{SupplierID: "SUP-003", ItemID: "ITM-MOT-0001", SupplierItemNumber: "SK50-2", LeadTimeDays: 0, MinOrderQty: 1, PackingUnitQty: 1, IsPrimary: true},
		{SupplierID: "SUP-002", ItemID: "ITM-RLY-0001", SupplierItemNumber: "SH-4 ｺｲﾙAC100V 4A", LeadTimeDays: 5, MinOrderQty: 1, PackingUnitQty: 1, IsPrimary: true},
	}
	if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&supplierItems).Error; err != nil {
		return fmt.Errorf("supplier_items seed failed: %w", err)
	}

	// 7. 単価履歴 (item_prices)
	itemPrices := []model.ItemPrice{
		{SupplierID: "SUP-003", ItemID: "ITM-MOT-0001", PurchasePrice: 109400, StartDate: parseDate("2026-07-01"), RevisionReason: "初期登録"},
		{SupplierID: "SUP-002", ItemID: "ITM-RLY-0001", PurchasePrice: 2260, StartDate: parseDate("2026-05-13"), RevisionReason: "初期登録"},
	}
	if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&itemPrices).Error; err != nil {
		return fmt.Errorf("item_prices seed failed: %w", err)
	}

	// 8. 倉庫 (warehouses)
	// warehouses := []model.Warehouse{
	// 	{WarehouseID: "WH-001", WarehouseName: "本社・本館・1F"},
	// }
	// if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&warehouses).Error; err != nil {
	// 	return fmt.Errorf("warehouses seed failed: %w", err)
	// }

	// 9. 従業員 (employees)
	employees := []model.Employee{
		{EmployeeID: "EMP-001", EmployeeName: "寺井孝文"},
	}
	if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&employees).Error; err != nil {
		return fmt.Errorf("employees seed failed: %w", err)
	}

	// 10. 在庫 (stocks)
	// stocks := []model.Stock{
	// 	{ItemID: "ITM-RLY-0001", WarehouseID: "WH-001", CurrentStock: 10, RackLocation: "A-01-02"},
	// }
	// if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&stocks).Error; err != nil {
	// 	return fmt.Errorf("stocks seed failed: %w", err)
	// }

	// // 11. 入出庫履歴 (stock_transactions)
	// stockTransactions := []model.StockTransaction{
	// 	{
	// 		ItemID:          "ITM-RLY-0001",
	// 		WarehouseID:     "WH-001",
	// 		TransactionType: "入庫",
	// 		Quantity:        10,
	// 		ActualUnitPrice: 2260,
	// 		TransactionDate: parseDateTime("2026-09-01 09:00:00"),
	// 		EmployeeID:      "EMP-001",
	// 	},
	// }
	// if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&stockTransactions).Error; err != nil {
	// 	return fmt.Errorf("stock_transactions seed failed: %w", err)
	// }

	// 12. 個体管理資産 (managed_assets)
	// managedAssets := []model.ManagedAsset{
	// 	{
	// 		AssetID:      "AST-0001",
	// 		ItemID:       "ITM-RLY-0001",
	// 		SerialNumber: "SN-2026-001",
	// 		Status:       "保管中",
	// 		EmployeeID:   "", // NULL相当
	// 	},
	// }
	// if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&managedAssets).Error; err != nil {
	// 	return fmt.Errorf("managed_assets seed failed: %w", err)
	// }

	fmt.Println("初期シードデータの登録が完了しました")
	return nil
}
