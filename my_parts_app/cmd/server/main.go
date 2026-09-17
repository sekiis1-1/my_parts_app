package main

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strings"

	"my_parts_app"
	"my_parts_app/internal/backup"
	"my_parts_app/internal/config"
	"my_parts_app/internal/database"
	"my_parts_app/internal/handler"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/service"

	"github.com/common-nighthawk/go-figure"
)

func main() {
	// 1. 設定読み込み
	cfg, err := config.LoadConfig("config.json")
	if err != nil {
		log.Fatalf("設定ファイル読み込みエラー: %v", err)
	}

	// 2. DB初期化
	if err := database.InitDB(cfg.DBPath); err != nil {
		log.Fatalf("DB初期化エラー: %v", err)
	}
	defer database.DB.Close()

	if err := database.InitSchema(); err != nil {
		log.Fatalf("スキーマ初期化エラー: %v", err)
	}
	// 3. バックアップタスク開始
	backupMgr := backup.NewBackupManager(database.DB, cfg)
	backupMgr.Start()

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

	csvHandler := handler.NewCsvHandler(
		categoryService,
		supplierService,
		warehouseService,
		employeeService,
		itemService,
		stockService,
		assetService,
	)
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

	http.HandleFunc("/api/csv/export", csvHandler.HandleExport)
	http.HandleFunc("/api/csv/import", csvHandler.HandleImport)

	// 6. フロントエンド静的ファイル配信 (404対策・SPA対応)
	subFS, err := fs.Sub(my_parts_app.FrontendFS, "frontend/dist")
	if err != nil {
		log.Fatalf("フロントエンド埋め込みエラー: %v", err)
	}

	fileServer := http.FileServer(http.FS(subFS))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// URLパスの正規化には path パッケージ（スラッシュ固定）を使用
		upath := path.Clean(r.URL.Path)

		if upath == "." || upath == "/" {
			fileServer.ServeHTTP(w, r)
			return
		}

		trimmedPath := strings.TrimPrefix(upath, "/")
		f, err := subFS.Open(trimmedPath)
		if err != nil {
			// 実ファイルが存在しない場合は index.html を返却 (SPAフォールバック)
			http.ServeFileFS(w, r, subFS, "index.html")
			return
		}
		f.Close()

		fileServer.ServeHTTP(w, r)
	})

	myFigure1 := figure.NewFigure("Aiwa Elevator", "doom", true)
	myFigure2 := figure.NewFigure("Parts System", "doom", true)
	figure.Write(log.Writer(), myFigure1)
	figure.Write(log.Writer(), myFigure2)

	// 7. サーバー起動
	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("==================================================\n")
	log.Printf("  社内パーツ管理システム 起動完了\n")
	log.Printf("  URL: http://localhost:%d\n", cfg.Port)
	log.Printf("==================================================\n")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("サーバー起動失敗: %v", err)
	}
}
