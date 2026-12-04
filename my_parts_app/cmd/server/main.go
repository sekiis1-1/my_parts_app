package main

import (
	"fmt"
	"log"
	"net/http"

	"my_parts_app"
	"my_parts_app/internal/backup"
	"my_parts_app/internal/config"
	"my_parts_app/internal/database"
	"my_parts_app/internal/logger"

	"my_parts_app/internal/handler"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/router"
	"my_parts_app/internal/service"

	"github.com/common-nighthawk/go-figure"
)

func main() {
	// 1. 設定読み込み
	cfg, err := config.LoadConfig("config.json")
	if err != nil {
		log.Fatalf("設定ファイル読み込みエラー: %v", err)
	}

	// ログの初期化（DBやサーバー起動処理の前に設定）
	if err := logger.InitLogger(cfg.LogPath); err != nil {
		log.Fatalf("ログ初期化エラー: %v", err)
	}

	if err := database.InitDB(cfg.DBPath); err != nil {
		log.Fatalf("DB初期化エラー: %v", err)
	}
	defer database.CloseDB()

	if err := database.InitSchema(); err != nil {
		log.Fatalf("スキーマ初期化エラー: %v", err)
	}

	// 3. バックアップタスク開始
	backupMgr := backup.NewBackupManager(database.DB, cfg)
	backupMgr.Start()

	// 4. Repository / Service / Handler 初期化
	categoryRepo := repository.NewCategoryRepository(database.DB)
	categoryService := service.NewCategoryService(categoryRepo)
	categoryHandler := handler.NewCategoryHandler(categoryService)

	itemRepo := repository.NewItemRepository(database.DB)
	itemService := service.NewItemService(itemRepo)
	itemHandler := handler.NewItemHandler(itemService)

	supplierRepo := repository.NewSupplierRepository(database.DB)
	supplierService := service.NewSupplierService(supplierRepo)
	supplierHandler := handler.NewSupplierHandler(supplierService)

	// warehouseRepo := repository.NewWarehouseRepository(database.DB)
	// warehouseService := service.NewWarehouseService(warehouseRepo)
	// warehouseHandler := handler.NewWarehouseHandler(warehouseService)

	employeeRepo := repository.NewEmployeeRepository(database.DB)
	employeeService := service.NewEmployeeService(employeeRepo)
	employeeHandler := handler.NewEmployeeHandler(employeeService)

	makerRepo := repository.NewMakerRepository(database.DB)
	makerService := service.NewMakerService(makerRepo)
	makerHandler := handler.NewMakerHandler(makerService)

	// stockRepo := repository.NewStockRepository(database.DB)
	// stockService := service.NewStockService(stockRepo)
	// stockHandler := handler.NewStockHandler(stockService)

	// assetRepo := repository.NewAssetRepository(database.DB)
	// assetService := service.NewAssetService(assetRepo)
	// assetHandler := handler.NewAssetHandler(assetService)

	// 発注管理の依存注入 (追加)
	poRepo := repository.NewPurchaseOrderRepository(database.DB, supplierRepo)
	// poService := service.NewPurchaseOrderService(poRepo, stockRepo)
	poService := service.NewPurchaseOrderService(poRepo, itemRepo)
	poService.SetMasterServices(supplierService, makerService, itemService)
	poHandler := handler.NewPurchaseOrderHandler(poService)

	csvHandler := handler.NewCsvHandler(
		categoryService,
		supplierService,
		// warehouseService,
		employeeService,
		itemService,
		// stockService,
		// assetService,
		makerService,
		poService,
	)
	csvHandler.SetDB(database.DB)

	// 初回起動時の初期CSVファイル取込
	if err := database.ImportInitialCSVFiles(csvHandler, "seed_csv"); err != nil {
		log.Fatalf("初期CSVインポートエラー: %v", err)
	}

	// 5. ルーター構築
	handlers := router.Handlers{
		Category: categoryHandler,
		Item:     itemHandler,
		Supplier: supplierHandler,
		// Warehouse: warehouseHandler,
		Employee: employeeHandler,
		Maker:    makerHandler,
		// Stock:     stockHandler,
		// Asset:         assetHandler,
		Csv:           csvHandler,
		PurchaseOrder: poHandler,
	}
	appRouter := router.NewRouter(handlers, my_parts_app.FrontendFS)

	// 6. アスキーアート表示
	myFigure1 := figure.NewFigure("Elevator", "doom", true)
	myFigure2 := figure.NewFigure("Ops Hub", "doom", true)
	myFigure1.Print()
	myFigure2.Print()

	// 7. サーバー起動
	addr := fmt.Sprintf(":%d", cfg.Port)
	fmt.Printf("==================================================\n")
	log.Printf("  社内業務管理システム 起動完了\n")
	log.Printf("  URL: http://localhost:%d\n", cfg.Port)
	fmt.Printf("==================================================\n")

	if err := http.ListenAndServe(addr, appRouter); err != nil {
		log.Fatalf("サーバー起動失敗: %v", err)
	}
}
