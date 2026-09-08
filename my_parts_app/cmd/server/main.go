package main

import (
	"fmt"
	"log"
	"net/http"

	"my_parts_app" // ★ 追加: ルートの embed.go を読み込む
	"my_parts_app/internal/backup"
	"my_parts_app/internal/config"
	"my_parts_app/internal/database"
	"my_parts_app/internal/handler"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/service"
)

func main() {
	// 1. 設定ファイルの読み込み
	cfg, err := config.LoadConfig("config.json")
	if err != nil {
		log.Fatalf("設定ファイルの読み込みに失敗しました: %v", err)
	}

	// 2. データベース初期化
	if err := database.InitDB(cfg.DBPath); err != nil {
		log.Fatalf("DB初期化失敗: %v", err)
	}
	defer database.CloseDB()

	backup.StartPeriodicBackup(database.DB, cfg)

	// 3. 各層の依存関係注入 (DI)
	itemRepo := repository.NewItemRepository(database.DB)
	itemService := service.NewItemService(itemRepo)
	itemHandler := handler.NewItemHandler(itemService)

	supplierRepo := repository.NewSupplierRepository(database.DB)
	supplierService := service.NewSupplierService(supplierRepo)
	supplierHandler := handler.NewSupplierHandler(supplierService)

	warehouseRepo := repository.NewWarehouseRepository(database.DB)
	warehouseService := service.NewWarehouseService(warehouseRepo)
	warehouseHandler := handler.NewWarehouseHandler(warehouseService)

	stockRepo := repository.NewStockRepository(database.DB)
	stockService := service.NewStockService(stockRepo)
	stockHandler := handler.NewStockHandler(stockService)

	// 4. APIルーティングの設定
	http.HandleFunc("/api/items", itemHandler.HandleItems)
	http.HandleFunc("/api/suppliers", supplierHandler.HandleSuppliers)
	http.HandleFunc("/api/warehouses", warehouseHandler.HandleWarehouses)
	http.HandleFunc("/api/stock", stockHandler.HandleStock)
	http.HandleFunc("/api/stock/transactions", stockHandler.HandleTransaction)

	// 5. 埋め込んだVue 3（SPA）の静的ファイルハンドラーの設定
	fileServer := http.FileServer(my_parts_app.GetFileSystem()) // ★ my_parts_app. を追加
	http.Handle("/", fileServer)

	// 6. サーバー起動
	addr := fmt.Sprintf(":%d", cfg.Port)
	fmt.Printf("==================================================\n")
	fmt.Printf("  社内パーツ管理システム 起動完了\n")
	fmt.Printf("  URL: http://localhost:%d\n", cfg.Port)
	fmt.Printf("==================================================\n")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
