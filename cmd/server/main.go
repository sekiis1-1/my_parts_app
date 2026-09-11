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
		log.Fatalf("設定ファイルの読み込みに失敗しました: %v", err)
	}

	// データベースの初期化
	if err := database.InitDB(cfg.DBPath); err != nil {
		log.Fatalf("DB初期化失敗: %v", err)
	}
	defer database.CloseDB()

	// スキーマの初期化
	if err := database.InitSchema(); err != nil {
		log.Fatalf("スキーマ初期化失敗: %v", err)
	}

	// バックアップの定期実行を開始
	backup.StartPeriodicBackup(database.DB, cfg)

	// 依存関係の注入
	categoryRepo := repository.NewCategoryRepository(database.DB)
	categoryService := service.NewCategoryService(categoryRepo)
	categoryHandler := handler.NewCategoryHandler(categoryService)

	supplierRepo := repository.NewSupplierRepository(database.DB)
	supplierService := service.NewSupplierService(supplierRepo)
	supplierHandler := handler.NewSupplierHandler(supplierService)

	warehouseRepo := repository.NewWarehouseRepository(database.DB)
	warehouseService := service.NewWarehouseService(warehouseRepo)
	warehouseHandler := handler.NewWarehouseHandler(warehouseService)

	employeeRepo := repository.NewEmployeeRepository(database.DB)
	employeeService := service.NewEmployeeService(employeeRepo)
	employeeHandler := handler.NewEmployeeHandler(employeeService)

	// HTTPハンドラの設定
	http.HandleFunc("/api/categories", categoryHandler.HandleCategories)
	http.HandleFunc("/api/suppliers", supplierHandler.HandleSuppliers)
	http.HandleFunc("/api/warehouses", warehouseHandler.HandleWarehouses)
	http.HandleFunc("/api/employees", employeeHandler.HandleEmployees)

	//　fileServerの設定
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
