package router

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"my_parts_app/internal/handler"

	"github.com/cockroachdb/errors"
)

type Handlers struct {
	Category *handler.CategoryHandler
	Item     *handler.ItemHandler
	Supplier *handler.SupplierHandler
	// Warehouse     *handler.WarehouseHandler
	Employee *handler.EmployeeHandler
	Maker    *handler.MakerHandler
	// Stock         *handler.StockHandler
	// Asset         *handler.AssetHandler
	Csv           *handler.CsvHandler
	PurchaseOrder *handler.PurchaseOrderHandler
}

// NewRouter ルーティングを設定した ServeMux を返却
func NewRouter(h Handlers, frontendFS fs.FS) (*http.ServeMux, error) {
	mux := http.NewServeMux()

	// 1. 分類マスタ
	mux.HandleFunc("/api/categories", h.Category.HandleCategories)
	mux.HandleFunc("/api/categories/sub", h.Category.HandleSubCategories)
	mux.HandleFunc("/api/categories/small", h.Category.HandleSmallCategories)

	// 2. 品目マスタ
	mux.HandleFunc("/api/items", h.Item.HandleItems)
	mux.HandleFunc("/api/items/next-id", h.Item.HandleNextID)

	// 3. 仕入先マスタ
	mux.HandleFunc("/api/suppliers", h.Supplier.HandleSuppliers)
	mux.HandleFunc("/api/supplier-items", h.Supplier.HandleSupplierItems)
	mux.HandleFunc("/api/supplier-items/prices", h.Supplier.HandlePriceHistory)

	// 4. 倉庫・従業員・メーカーマスタ
	// if h.Warehouse != nil {
	// 	mux.HandleFunc("/api/warehouses", h.Warehouse.HandleWarehouses)
	// }
	mux.HandleFunc("/api/employees", h.Employee.HandleEmployees)
	mux.HandleFunc("/api/makers", h.Maker.HandleMakers) // ★追加: メーカー一覧/登録API

	// // 5. 在庫管理（コメントアウト解除時用）
	// if h.Stock != nil {
	// 	mux.HandleFunc("/api/stock", h.Stock.HandleStock)
	// 	mux.HandleFunc("/api/stock/transactions", h.Stock.HandleTransactions)
	// }

	// 6. 社内資産管理（コメントアウト解除時用）
	// if h.Asset != nil {
	// 	mux.HandleFunc("/api/assets", h.Asset.HandleAssets)
	// 	mux.HandleFunc("/api/assets/register", h.Asset.HandleRegister)
	// 	mux.HandleFunc("/api/assets/assign", h.Asset.HandleAssign)
	// 	mux.HandleFunc("/api/assets/return", h.Asset.HandleReturn)
	// 	mux.HandleFunc("/api/assets/employee", h.Asset.HandleEmployeeAssets)
	// }

	// 7. 発注・入荷管理
	if h.PurchaseOrder != nil {
		mux.HandleFunc("/api/purchase-orders", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				h.PurchaseOrder.CreateOrder(w, r)
			} else if r.Method == http.MethodGet {
				h.PurchaseOrder.GetAllOrders(w, r)
			} else {
				http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			}
		})
		mux.HandleFunc("/api/purchase-orders/bulk", h.PurchaseOrder.CreateBulkOrders)
		mux.HandleFunc("/api/purchase-orders/integrated", h.PurchaseOrder.CreateIntegratedOrder)
		mux.HandleFunc("/api/purchase-orders/bulk-integrated", h.PurchaseOrder.CreateIntegratedBulkOrders)
		mux.HandleFunc("/api/purchase-orders/", h.PurchaseOrder.HandleOrderByID)
	}

	// 8. CSV管理
	mux.HandleFunc("/api/csv/export", h.Csv.HandleExport)
	mux.HandleFunc("/api/csv/import", h.Csv.HandleImport)

	// 9. フロントエンド静的ファイル配信 (SPA対応フォールバック)
	subFS, err := fs.Sub(frontendFS, "frontend/dist")
	if err != nil {
		return nil, errors.Wrap(err, "フロントエンド埋め込みエラー (frontend/dist)")
	}

	fileServer := http.FileServer(http.FS(subFS))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		upath := path.Clean(r.URL.Path)

		if upath == "." || upath == "/" {
			fileServer.ServeHTTP(w, r)
			return
		}

		trimmedPath := strings.TrimPrefix(upath, "/")
		f, err := subFS.Open(trimmedPath)
		if err != nil {
			http.ServeFileFS(w, r, subFS, "index.html")
			return
		}
		f.Close()

		fileServer.ServeHTTP(w, r)
	})

	return mux, nil
}
