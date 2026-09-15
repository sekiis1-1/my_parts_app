package main

import (
	"fmt"
	"log"
	"net/http"

	"my_parts_app"
	"my_parts_app/internal/backup"
	"my_parts_app/internal/config"
	"my_parts_app/internal/database"
	"my_parts_app/internal/handler"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/service"
)

func main() {
	// 設定ファイルの読み込み
	cfg, err := config.LoadConfig("config.json")
	if err != nil {
		log.Printf("設定ファイル読み込み警告 (デフォルト値を使用します): %v", err)
		cfg = &config.Config{Port: 8080, DBPath: "database.sqlite"}
	}

	if err := database.InitDB(cfg.DBPath); err != nil {
		log.Fatalf("DB接続失敗: %v", err)
	}
	defer database.CloseDB()

	if err := database.InitSchema(); err != nil {
		log.Fatalf("スキーマ初期化失敗: %v", err)
	}

	// バックアップの定期実行を開始
	backup.StartPeriodicBackup(database.DB, cfg)

	// 依存関係の注入
	categoryRepo := repository.NewCategoryRepository(database.DB)
	categoryService := service.NewCategoryService(categoryRepo)
	categoryHandler := handler.NewCategoryHandler(categoryService)

	itemRepo := repository.NewItemRepository(database.DB)
	itemService := service.NewItemService(itemRepo, categoryRepo)
	itemHandler := handler.NewItemHandler(itemService)

	supplierRepo := repository.NewSupplierRepository(database.DB)
	supplierService := service.NewSupplierService(supplierRepo)
	supplierHandler := handler.NewSupplierHandler(supplierService)

	warehouseRepo := repository.NewWarehouseRepository(database.DB)
	warehouseService := service.NewWarehouseService(warehouseRepo)
	warehouseHandler := handler.NewWarehouseHandler(warehouseService)

	employeeRepo := repository.NewEmployeeRepository(database.DB)
	employeeService := service.NewEmployeeService(employeeRepo)
	employeeHandler := handler.NewEmployeeHandler(employeeService)

	stockRepo := repository.NewStockRepository(database.DB)
	stockService := service.NewStockService(stockRepo)
	stockHandler := handler.NewStockHandler(stockService)

	assetRepo := repository.NewAssetRepository(database.DB)
	assetService := service.NewAssetService(assetRepo)
	assetHandler := handler.NewAssetHandler(assetService)

	// ルーティング設定
	http.HandleFunc("/api/categories", categoryHandler.HandleCategories)
	http.HandleFunc("/api/categories/sub", categoryHandler.HandleSubCategories)     // Phase 2 追加
	http.HandleFunc("/api/categories/small", categoryHandler.HandleSmallCategories) // Phase 2 追加

	http.HandleFunc("/api/items", itemHandler.HandleItems) // Phase 3 追加
	http.HandleFunc("/api/items/next-id", itemHandler.HandleNextID)

	http.HandleFunc("/api/suppliers", supplierHandler.HandleSuppliers)
	http.HandleFunc("/api/supplier-items", supplierHandler.HandleSupplierItems) // Phase 4 追加
	http.HandleFunc("/api/supplier-items/prices", supplierHandler.HandlePriceHistory)

	http.HandleFunc("/api/warehouses", warehouseHandler.HandleWarehouses)
	http.HandleFunc("/api/employees", employeeHandler.HandleEmployees)

	http.HandleFunc("/api/stock", stockHandler.HandleStock)
	http.HandleFunc("/api/stock/transactions", stockHandler.HandleTransactions)

	http.HandleFunc("/api/assets", assetHandler.HandleAssets)
	http.HandleFunc("/api/assets/register", assetHandler.HandleRegister)
	http.HandleFunc("/api/assets/assign", assetHandler.HandleAssign)
	http.HandleFunc("/api/assets/return", assetHandler.HandleReturn)
	http.HandleFunc("/api/assets/employee", assetHandler.HandleEmployeeAssets)

	// fileServerの設定
	fileServer := http.FileServer(my_parts_app.GetFileSystem())
	http.Handle("/", fileServer)

	// serverの起動
	addr := fmt.Sprintf(":%d", cfg.Port)
	fmt.Printf("==================================================\n")
	fmt.Printf("  社内パーツ管理システム 起動完了\n")
	fmt.Printf("  URL: http://localhost:%d\n", cfg.Port)
	fmt.Printf("==================================================\n")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
