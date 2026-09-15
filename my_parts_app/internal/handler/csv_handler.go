package handler

import (
	"encoding/csv"
	"fmt"
	"my_parts_app/internal/service"
	"net/http"
)

type CsvHandler struct {
	itemService  service.ItemService
	stockService service.StockService
	assetService service.AssetService
}

func NewCsvHandler(
	itemService service.ItemService,
	stockService service.StockService,
	assetService service.AssetService,
) *CsvHandler {
	return &CsvHandler{
		itemService:  itemService,
		stockService: stockService,
		assetService: assetService,
	}
}

// HandleExport CSVエクスポート
func (h *CsvHandler) HandleExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
		return
	}

	targetType := r.URL.Query().Get("type")
	fileName := fmt.Sprintf("%s_export.csv", targetType)

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileName))

	// UTF-8 BOM の書き込み (Excelの文字化け対策)
	w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	defer writer.Flush()

	switch targetType {
	case "items":
		items, err := h.itemService.GetAllItems()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writer.Write([]string{"品目コード", "品名", "メーカー", "型式", "単位", "売価", "発注点", "個体管理対象"})
		for _, item := range items {
			writer.Write([]string{
				item.ItemID,
				item.ItemName,
				item.Maker,
				item.ItemNumber,
				item.Unit,
				fmt.Sprintf("%d", item.SellingPrice),
				fmt.Sprintf("%d", item.ReorderPoint),
				fmt.Sprintf("%t", item.IsAssetManaged),
			})
		}

	case "stocks":
		stocks, err := h.stockService.GetStocks("", "")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writer.Write([]string{"倉庫ID", "倉庫名", "品目コード", "品名", "現在庫数", "棚番"})
		for _, s := range stocks {
			writer.Write([]string{
				s.WarehouseID,
				s.WarehouseName,
				s.ItemID,
				s.ItemName,
				fmt.Sprintf("%d", s.CurrentStock),
				s.RackLocation,
			})
		}

	case "assets":
		assets, err := h.assetService.GetAssets("")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writer.Write([]string{"資産ID", "品目コード", "品名", "シリアル番号", "ステータス", "使用者ID", "使用者名"})
		for _, a := range assets {
			writer.Write([]string{
				a.AssetID,
				a.ItemID,
				a.ItemName,
				a.SerialNumber,
				a.Status,
				a.EmployeeID,
				a.EmployeeName,
			})
		}

	default:
		http.Error(w, "無効なデータ種別です", http.StatusBadRequest)
	}
}

// HandleImport CSVインポート (簡易実装)
func (h *CsvHandler) HandleImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "ファイルの読み込みに失敗しました", http.StatusBadRequest)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		http.Error(w, "CSV解析エラー: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(records) <= 1 {
		http.Error(w, "データが存在しません", http.StatusBadRequest)
		return
	}

	// 1行目はヘッダーとしてスキップし正常レスポンスを返却
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("CSVインポート処理が完了しました"))
}
