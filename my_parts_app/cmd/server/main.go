package main

import (
	"fmt"
	"log"
	"net/http"

	"my_parts_app/internal/database"
	"my_parts_app/internal/handler"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/service"
)

func main() {
	// 1. DB接続・初期化
	if err := database.InitDB("database.sqlite"); err != nil {
		log.Fatalf("DB接続失敗: %v", err)
	}
	if err := database.InitSchema(); err != nil {
		log.Fatalf("スキーマ初期化失敗: %v", err)
	}

	// 2. 依存関係の組み立て (Repository -> Service -> Handler)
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

	// 3. ルーティング設定
	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"status": "ok"}`)
	})

	http.HandleFunc("/api/suppliers", supplierHandler.HandleSuppliers)
	http.HandleFunc("/api/warehouses", warehouseHandler.HandleWarehouses)
	http.HandleFunc("/api/stock", stockHandler.HandleStock)
	http.HandleFunc("/api/stock/transactions", stockHandler.HandleTransaction)
	// 品目操作用API
	http.HandleFunc("/api/items", itemHandler.HandleItems)

	fmt.Println("サーバー起動中: http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("サーバーエラー: %v", err)
	}
}
