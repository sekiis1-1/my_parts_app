package handler

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"my_parts_app/internal/model"
	"my_parts_app/internal/service"
	"my_parts_app/internal/utils"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type CsvHandler struct {
	categoryService service.CategoryService
	supplierService service.SupplierService
	// warehouseService service.WarehouseService
	employeeService service.EmployeeService
	itemService     service.ItemService
	// stockService     service.StockService
	// assetService     service.AssetService
	makerService service.MakerService
}

func NewCsvHandler(
	categoryService service.CategoryService,
	supplierService service.SupplierService,
	// warehouseService service.WarehouseService,
	employeeService service.EmployeeService,
	itemService service.ItemService,
	// stockService service.StockService,
	// assetService service.AssetService,
	makerService service.MakerService,
) *CsvHandler {
	return &CsvHandler{
		categoryService: categoryService,
		supplierService: supplierService,
		// warehouseService: warehouseService,
		employeeService: employeeService,
		itemService:     itemService,
		// stockService:     stockService,
		// assetService:     assetService,
		makerService: makerService,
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

	var err error // ★ switch 文および後続のエラーチェック用

	switch targetType {
	// --- 独立マスタのエクスポート ---
	case "categories":
		categories, err := h.categoryService.GetAllCategories()
		if err == nil {
			writer.Write([]string{"カテゴリID", "カテゴリ名"})
			for _, c := range categories {
				writer.Write([]string{c.CategoryID, c.CategoryName})
			}
		}

	// --- 中分類マスタ エクスポート ---
	case "sub_categories":
		subCategories, err := h.categoryService.GetAllSubCategories()
		if err == nil {
			writer.Write([]string{"中分類ID", "大分類ID", "中分類名"})
			for _, sub := range subCategories {
				writer.Write([]string{sub.SubCategoryID, sub.CategoryID, sub.SubCategoryName})
			}
		}

	// --- 小分類マスタ エクスポート ---
	case "small_categories":
		smallCategories, err := h.categoryService.GetAllSmallCategories()
		if err == nil {
			writer.Write([]string{"小分類ID", "中分類ID", "小分類名", "ソート順", "備考"})
			for _, sm := range smallCategories {
				writer.Write([]string{
					sm.SmallCategoryID,
					sm.SubCategoryID,
					sm.SmallCategoryName,
					strconv.Itoa(sm.SortNum),
					sm.Notes,
				})
			}
		}

	case "suppliers":
		suppliers, err := h.supplierService.GetAllSuppliers()
		if err == nil {
			writer.Write([]string{"仕入先ID", "仕入先名", "担当者名", "電話番号", "メールアドレス", "住所"})
			for _, s := range suppliers {
				writer.Write([]string{
					s.SupplierID,
					s.SupplierName,
					s.ContactPerson,
					s.Phone,
					s.Email,
					s.Notes,
				})
			}
		}
	// case "warehouses":
	// 	warehouses, err := h.warehouseService.GetAllWarehouses()
	// 	if err != nil {
	// 		http.Error(w, err.Error(), http.StatusInternalServerError)
	// 		return
	// 	}
	// 	writer.Write([]string{"倉庫ID", "倉庫名"})
	// 	for _, wHouse := range warehouses {
	// 		writer.Write([]string{
	// 			wHouse.WarehouseID,
	// 			wHouse.WarehouseName,
	// 		})
	// 	}
	case "employees":
		employees, err := h.employeeService.GetAllEmployees()
		if err == nil {
			writer.Write([]string{"従業員ID", "従業員名"})
			for _, e := range employees {
				writer.Write([]string{e.EmployeeID, e.EmployeeName})
			}
		}

	case "makers":
		makers, err := h.makerService.GetAllMakers()
		if err == nil {
			writer.Write([]string{"メーカーID", "メーカー名"})
			for _, m := range makers {
				writer.Write([]string{m.MakerID, m.MakerName})
			}
		}

	case "items":
		items, err := h.itemService.GetAllItems()
		if err == nil {
			writer.Write([]string{
				"品目コード",
				"小分類ID",
				"品目タイプ",
				"メーカー",
				"品名",
				"型式",
				"補足",
				"単位",
				"売価",
				"売価更新日",
				"発注点",
				"個体管理対象",
			})
			for _, item := range items {
				updatedAtStr := ""
				if item.SellingPriceUpdatedAt != nil && !item.SellingPriceUpdatedAt.IsZero() {
					updatedAtStr = item.SellingPriceUpdatedAt.Format("2006-01-02 15:04:05")
				}
				writer.Write([]string{
					item.ItemID,
					item.SmallCategoryID,
					item.ItemType,
					item.Maker,
					item.ItemName,
					item.ItemNumber,
					item.Notes,
					item.Unit,
					fmt.Sprintf("%.2f", item.SellingPrice),
					updatedAtStr,
					strconv.Itoa(item.ReorderPoint),
					fmt.Sprintf("%t", item.IsAssetManaged),
				})
			}

			// case "stocks":
			// 	stocks, err := h.stockService.GetStocks("", "")
			// 	if err != nil {
			// 		http.Error(w, err.Error(), http.StatusInternalServerError)
			// 		return
			// 	}
			// 	writer.Write([]string{"倉庫ID", "倉庫名", "品目コード", "品名", "現在庫数", "棚番"})
			// 	for _, s := range stocks {
			// 		writer.Write([]string{
			// 			s.WarehouseID,
			// 			s.WarehouseName,
			// 			s.ItemID,
			// 			s.ItemName,
			// 			fmt.Sprintf("%d", s.CurrentStock),
			// 			s.RackLocation,
			// 		})
			// 	}

			// case "assets":
			// 	assets, err := h.assetService.GetAssets("")
			// 	if err != nil {
			// 		http.Error(w, err.Error(), http.StatusInternalServerError)
			// 		return
			// 	}
			// 	writer.Write([]string{"資産ID", "品目コード", "品名", "シリアル番号", "ステータス", "使用者ID", "使用者名"})
			// 	for _, a := range assets {
			// 		writer.Write([]string{
			// 			a.AssetID,
			// 			a.ItemID,
			// 			a.ItemName,
			// 			a.SerialNumber,
			// 			a.Status,
			// 			a.EmployeeID,
			// 			a.EmployeeName,
			// 		})
			// 	}
		}

	case "supplier_items":
		err = h.exportSupplierItems(writer)

	case "item_prices":
		err = h.exportItemPrices(writer)

	default:
		http.Error(w, "無効なデータ種別です", http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// HandleImport CSVインポート処理
func (h *CsvHandler) HandleImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
		return
	}

	targetType := r.FormValue("type")
	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "ファイルの読み込みに失敗しました", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// UTF-8 BOM除去処理
	buf := new(bytes.Buffer)
	io.Copy(buf, file)
	content := bytes.TrimPrefix(buf.Bytes(), []byte{0xEF, 0xBB, 0xBF})

	reader := csv.NewReader(bytes.NewReader(content))

	reader.LazyQuotes = true    // クォート囲みの揺れを許容
	reader.FieldsPerRecord = -1 // 行ごとの列数不一致を許容

	records, err := reader.ReadAll()

	if err != nil {
		http.Error(w, fmt.Sprintf("CSVの読み込み解析エラー: %v (※ファイルがUTF-8で保存されているか確認してください)", err), http.StatusBadRequest)
		return
	}
	if len(records) <= 1 {
		http.Error(w, "インポート対象のデータ行が存在しません (ヘッダー行のみ、または空ファイルです)", http.StatusBadRequest)
		return
	}

	// ヘッダー行を除くデータ行
	dataRows := records[1:]

	switch targetType {
	case "categories":
		err = h.importCategories(dataRows)
	case "sub_categories":
		err = h.importSubCategories(dataRows)
	case "small_categories":
		err = h.importSmallCategories(dataRows)
	case "suppliers":
		err = h.importSuppliers(dataRows)
	// case "warehouses":
	// 	err = h.importWarehouses(dataRows)
	case "employees":
		err = h.importEmployees(dataRows)
	case "makers":
		err = h.importMakers(dataRows)
	case "items":
		err = h.importItems(dataRows)
	case "supplier_items":
		err = h.importSupplierItems(dataRows)
	case "item_prices":
		err = h.importItemPrices(dataRows)
	default:
		http.Error(w, "指定されたデータ種別のインポートは未対応です", http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, fmt.Sprintf("インポート失敗: %v", err), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("CSVインポート処理が正常に完了しました"))
}

func (h *CsvHandler) exportSupplierItems(writer *csv.Writer) error {
	items, err := h.supplierService.GetAllSupplierItems()
	if err != nil {
		return err
	}

	writer.Write([]string{
		"仕入先ID",
		"品目コード",
		"仕入先品番",
		"標準納入日数",
		"最小発注数量",
		"梱包単位数量",
		"メイン仕入先フラグ",
		"初期仕入単価",
	})

	for _, item := range items {
		writer.Write([]string{
			item.SupplierID,
			item.ItemID,
			item.SupplierItemNumber,
			strconv.Itoa(item.LeadTimeDays),
			strconv.Itoa(item.MinOrderQty),
			strconv.Itoa(item.PackingUnitQty),
			fmt.Sprintf("%t", item.IsPrimary),
			fmt.Sprintf("%.2f", item.LatestPurchasePrice),
		})
	}
	return nil
}

// 2. 仕入単価改定履歴 (item_prices) エクスポート
// ==========================================
func (h *CsvHandler) exportItemPrices(writer *csv.Writer) error {
	prices, err := h.supplierService.GetAllItemPrices()
	if err != nil {
		return err
	}

	writer.Write([]string{
		"単価履歴ID",
		"仕入先ID",
		"品目コード",
		"仕入単価",
		"適用開始日",
		"改定理由",
	})

	for _, p := range prices {
		startDateStr := ""
		if !p.StartDate.IsZero() {
			startDateStr = p.StartDate.Format("2006-01-02")
		}

		writer.Write([]string{
			strconv.Itoa(p.PriceID),
			p.SupplierID,
			p.ItemID,
			fmt.Sprintf("%.2f", p.PurchasePrice),
			startDateStr,
			p.RevisionReason,
		})
	}
	return nil
}

// --- 独立マスタ別インポート処理 ---

func (h *CsvHandler) importCategories(rows [][]string) error {
	for i, row := range rows {
		if len(row) < 2 {
			return fmt.Errorf("%d行目: 列数が不足しています", i+2)
		}
		cat := model.Category{
			CategoryID:   row[0],
			CategoryName: row[1],
		}
		if err := h.categoryService.UpsertCategory(&cat); err != nil {
			return fmt.Errorf("%d行目 [%s] 登録エラー: %w", i+2, cat.CategoryID, err)
		}
	}
	return nil
}

// 【追加】中分類インポート関数
func (h *CsvHandler) importSubCategories(rows [][]string) error {
	for i, row := range rows {
		if len(row) < 3 {
			return fmt.Errorf("%d行目: 列数が不足しています (中分類ID, 大分類ID, 中分類名が必要)", i+2)
		}
		subCat := model.SubCategory{
			SubCategoryID:   row[0],
			CategoryID:      row[1],
			SubCategoryName: row[2],
		}
		if err := h.categoryService.UpsertSubCategory(&subCat); err != nil {
			return fmt.Errorf("%d行目 [%s] 登録エラー: %w", i+2, subCat.SubCategoryID, err)
		}
	}
	return nil
}

// 【追加】小分類インポート関数
func (h *CsvHandler) importSmallCategories(rows [][]string) error {
	for i, row := range rows {
		if len(row) < 3 {
			return fmt.Errorf("%d行目: 列数が不足しています (小分類ID, 中分類ID, 小分類名が必要)", i+2)
		}

		sortNum := 0
		if len(row) > 3 && row[3] != "" {
			var err error
			sortNum, err = strconv.Atoi(row[3])
			if err != nil {
				return fmt.Errorf("%d行目: ソート順は数値で指定してください", i+2)
			}
		}

		notes := ""
		if len(row) > 4 {
			notes = row[4]
		}

		smallCat := model.SmallCategory{
			SmallCategoryID:   row[0],
			SubCategoryID:     row[1],
			SmallCategoryName: row[2],
			SortNum:           sortNum,
			Notes:             notes,
		}

		if err := h.categoryService.UpsertSmallCategory(&smallCat); err != nil {
			return fmt.Errorf("%d行目 [%s] 登録エラー: %w", i+2, smallCat.SmallCategoryID, err)
		}
	}
	return nil
}

func (h *CsvHandler) importSuppliers(rows [][]string) error {
	for i, row := range rows {
		if len(row) < 2 {
			return fmt.Errorf("%d行目: 列数が不足しています", i+2)
		}
		sup := model.Supplier{
			SupplierID:   row[0],
			SupplierName: row[1],
		}
		if len(row) > 2 {
			sup.ContactPerson = row[2]
		}
		if len(row) > 3 {
			sup.Phone = row[3]
		}
		if len(row) > 4 {
			sup.Email = row[4]
		}
		if len(row) > 5 {
			sup.Notes = row[5]
		}

		if err := h.supplierService.UpsertSupplier(&sup); err != nil {
			return fmt.Errorf("%d行目 [%s] 登録エラー: %w", i+2, sup.SupplierID, err)
		}
	}
	return nil
}

// func (h *CsvHandler) importWarehouses(rows [][]string) error {
// 	for i, row := range rows {
// 		if len(row) < 1 {
// 			return fmt.Errorf("%d行目: 列数が不足しています", i+2)
// 		}
// 		wh := model.Warehouse{
// 			WarehouseID:   row[0],
// 			WarehouseName: row[1],
// 		}

// 		if err := h.warehouseService.UpsertWarehouse(&wh); err != nil {
// 			return fmt.Errorf("%d行目 [%s] 登録エラー: %w", i+2, wh.WarehouseID, err)
// 		}
// 	}
// 	return nil
// }

func (h *CsvHandler) importEmployees(rows [][]string) error {
	for i, row := range rows {
		if len(row) < 2 {
			return fmt.Errorf("%d行目: 列数が不足しています", i+2)
		}
		emp := model.Employee{
			EmployeeID:   row[0],
			EmployeeName: row[1],
		}

		if err := h.employeeService.UpsertEmployee(&emp); err != nil {
			return fmt.Errorf("%d行目 [%s] 登録エラー: %w", i+2, emp.EmployeeID, err)
		}
	}
	return nil
}

func (h *CsvHandler) importMakers(rows [][]string) error {
	for i, row := range rows {
		getCol := func(idx int) string {
			if idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
			return ""
		}
		makerID := getCol(0)
		makerName := getCol(1)
		if makerID == "" && makerName == "" {
			continue
		}
		m := model.Maker{MakerID: makerID, MakerName: makerName}
		if err := h.makerService.UpsertMaker(&m); err != nil {
			return fmt.Errorf("%d行目 [%s] 登録エラー: %w", i+2, makerID, err)
		}
	}
	return nil
}

// importItems 品目マスタのCSVインポート処理
func (h *CsvHandler) importItems(rows [][]string) error {
	for i, row := range rows {
		getCol := func(idx int) string {
			if idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
			return ""
		}

		itemNameTrimmed := strings.TrimSpace(strings.ReplaceAll(getCol(4), "　", " "))
		itemNumberTrimmed := strings.TrimSpace(strings.ReplaceAll(getCol(5), "　", " "))

		// 品名・型式の両方が空の場合はスキップ
		if itemNameTrimmed == "" && itemNumberTrimmed == "" {
			continue
		}

		// 途中に混入した見出し・ヘッダー行の自動スキップ
		if getCol(0) == "item_id" || itemNameTrimmed == "品名" || getCol(12) == "supplier_name" {
			continue
		}

		itemID := getCol(0)
		smallCategoryID := getCol(1)
		if smallCategoryID == "" {
			smallCategoryID = "NOT"
		}

		itemType := getCol(2)
		if itemType == "" {
			itemType = "PARTS"
		}

		// 1. メーカー名の検証・照合・自動登録
		rawMaker := getCol(3)
		verifiedMakerName, err := h.makerService.ValidateAndGetMakerName(rawMaker)
		if err != nil {
			return fmt.Errorf("%d行目: メーカー名検証エラー [%s]: %w", i+2, rawMaker, err)
		}

		// 2. 仕入先名（13列目/インデックス12）から仕入先IDを動的検証・取得
		rawSupplier := getCol(12)
		supplierID, err := h.supplierService.ValidateAndGetSupplierID(rawSupplier)
		if err != nil {
			return fmt.Errorf("%d行目: 仕入先名検証エラー [%s]: %w", i+2, rawSupplier, err)
		}

		notes := getCol(6)
		unit := getCol(7)
		if unit == "" {
			unit = "個"
		}

		// 3. 仕入値の取得・パース
		purchasePrice := 0.0
		if rawPrice := getCol(8); rawPrice != "" {
			parsedPrice, err := utils.ParseCurrencyString(rawPrice)
			if err != nil {
				return fmt.Errorf("%d行目: 単価パースエラー [%s]: %w", i+2, rawPrice, err)
			}
			purchasePrice = parsedPrice
		}

		// ★ 売価未確定のため仕入れ値の1.7倍を代入（四捨五入）
		sellingPrice := math.Round(purchasePrice * 1.7)

		// 4. 仕入値更新日（和暦 R8.9.1 / 西暦 両対応）のパース
		var sellingPriceUpdatedAt time.Time
		if rawDate := getCol(9); rawDate != "" {
			parsedDate, err := utils.ParseFlexibleDate(rawDate)
			if err != nil {
				return fmt.Errorf("%d行目: 日付パースエラー [%s]: %w", i+2, rawDate, err)
			}
			sellingPriceUpdatedAt = parsedDate
		}

		reorderPoint := 0
		if rawRP := getCol(10); rawRP != "" {
			if rp, err := strconv.Atoi(rawRP); err == nil {
				reorderPoint = rp
			}
		}

		isAssetManaged := false
		if rawAsset := strings.ToLower(getCol(11)); rawAsset != "" {
			isAssetManaged = rawAsset == "1" || rawAsset == "true" || rawAsset == "真"
		}

		// ItemID自動採番判定
		if itemID == "" {
			var existingItem *model.Item
			if itemNumberTrimmed != "" {
				existingItem, _ = h.itemService.GetItemByItemNumber(itemNumberTrimmed)
			}
			if existingItem != nil {
				itemID = existingItem.ItemID
			} else {
				nextID, err := h.itemService.GenerateNextItemID(smallCategoryID)
				if err != nil {
					return fmt.Errorf("%d行目: 採番エラー: %w", i+2, err)
				}
				itemID = nextID
			}
		}

		// A. items テーブルへ登録
		item := model.Item{
			ItemID:                itemID,
			SmallCategoryID:       smallCategoryID,
			ItemType:              itemType,
			Maker:                 verifiedMakerName,
			ItemName:              itemNameTrimmed,
			ItemNumber:            itemNumberTrimmed,
			Notes:                 notes,
			Unit:                  unit,
			SellingPrice:          sellingPrice,
			SellingPriceUpdatedAt: &sellingPriceUpdatedAt,
			ReorderPoint:          reorderPoint,
			IsAssetManaged:        isAssetManaged,
		}

		if err := h.itemService.UpsertItem(&item); err != nil {
			return fmt.Errorf("%d行目 [%s] 品目登録エラー: %w", i+2, item.ItemID, err)
		}

		// B. supplier_items および item_prices テーブルへ同時登録
		if purchasePrice > 0 {
			supplierItem := model.SupplierItem{
				SupplierID:         supplierID, // 13列目から判定された仕入先ID
				ItemID:             itemID,
				SupplierItemNumber: itemNumberTrimmed, // 型式を仕入先品番に代入 (NULL化防止)
				IsPrimary:          true,
				MinOrderQty:        1,
				PackingUnitQty:     1,
			}
			if err := h.supplierService.UpsertSupplierItem(&supplierItem); err != nil {
				return fmt.Errorf("%d行目 [%s] 取扱設定登録エラー: %w", i+2, itemID, err)
			}

			itemPrice := model.ItemPrice{
				SupplierID:     supplierID, // 13列目から判定された仕入先ID
				ItemID:         itemID,
				PurchasePrice:  purchasePrice,
				StartDate:      sellingPriceUpdatedAt,
				RevisionReason: "CSV一括インポート初期登録",
			}
			if err := h.supplierService.AddItemPrice(&itemPrice); err != nil {
				return fmt.Errorf("%d行目 [%s] 単価履歴登録エラー: %w", i+2, itemID, err)
			}
		}
	}
	return nil
}

func (h *CsvHandler) importSupplierItems(rows [][]string) error {
	for i, row := range rows {
		getCol := func(idx int) string {
			if idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
			return ""
		}

		supplierID := getCol(0)
		itemID := getCol(1)

		if supplierID == "" && itemID == "" {
			continue
		}
		if supplierID == "" || itemID == "" {
			return fmt.Errorf("%d行目: 仕入先IDと品目コードは共に必須です", i+2)
		}

		supplierItemNumber := getCol(2)

		// 数値項目のパースヘルパー (カンマ除去対応)
		parseInt := func(colIdx int, colName string) (int, error) {
			raw := strings.ReplaceAll(getCol(colIdx), ",", "")
			if raw == "" {
				return 0, nil
			}
			v, err := strconv.Atoi(raw)
			if err != nil {
				return 0, fmt.Errorf("%d行目: %sの数値変換エラー (%s)", i+2, colName, raw)
			}
			return v, nil
		}

		leadTimeDays, err := parseInt(3, "標準納入日数")
		if err != nil {
			return err
		}

		minOrderQty, err := parseInt(4, "最小発注数量")
		if err != nil {
			return err
		}

		packingUnitQty, err := parseInt(5, "梱包単位数量")
		if err != nil {
			return err
		}

		// ブール値の柔軟なパース
		isPrimary := false
		if raw := strings.ToLower(getCol(6)); raw != "" {
			isPrimary = raw == "1" || raw == "true" || raw == "t" || raw == "yes" || raw == "真"
		}

		// 初期仕入単価のパース
		latestPrice := 0.0
		if rawPrice := getCol(7); rawPrice != "" {
			parsed, err := utils.ParseCurrencyString(rawPrice)
			if err != nil {
				return fmt.Errorf("%d行目: 初期仕入単価のパースエラー: %w", i+2, err)
			}
			latestPrice = parsed
		}

		supplierItem := model.SupplierItem{
			SupplierID:          supplierID,
			ItemID:              itemID,
			SupplierItemNumber:  supplierItemNumber,
			LeadTimeDays:        leadTimeDays,
			MinOrderQty:         minOrderQty,
			PackingUnitQty:      packingUnitQty,
			IsPrimary:           isPrimary,
			LatestPurchasePrice: latestPrice,
		}

		if err := h.supplierService.UpsertSupplierItem(&supplierItem); err != nil {
			return fmt.Errorf("%d行目 [%s - %s] DB登録エラー: %w", i+2, supplierID, itemID, err)
		}
	}
	return nil
}

func (h *CsvHandler) importItemPrices(rows [][]string) error {
	for i, row := range rows {
		getCol := func(idx int) string {
			if idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
			return ""
		}

		priceIDRaw := getCol(0)
		supplierID := getCol(1)
		itemID := getCol(2)

		if supplierID == "" && itemID == "" {
			continue
		}
		if supplierID == "" || itemID == "" {
			return fmt.Errorf("%d行目: 仕入先IDと品目コードは共に必須です", i+2)
		}

		priceID := 0
		if priceIDRaw != "" {
			if v, err := strconv.Atoi(priceIDRaw); err == nil {
				priceID = v
			}
		}

		purchasePrice := 0.0
		if rawPrice := getCol(3); rawPrice != "" {
			parsedPrice, err := utils.ParseCurrencyString(rawPrice)
			if err != nil {
				return fmt.Errorf("%d行目: 仕入単価パースエラー: %w", i+2, err)
			}
			purchasePrice = parsedPrice
		}

		var startDate time.Time
		if rawDate := getCol(4); rawDate != "" {
			if t, err := time.Parse("2006-01-02", rawDate); err == nil {
				startDate = t
			} else if t, err := time.Parse("2006-01-02 15:04:05", rawDate); err == nil {
				startDate = t
			} else {
				return fmt.Errorf("%d行目: 適用開始日のフォーマットが不正です (YYYY-MM-DD): %s", i+2, rawDate)
			}
		} else {
			startDate = time.Now()
		}

		revisionReason := getCol(5)

		itemPrice := model.ItemPrice{
			PriceID:        priceID,
			SupplierID:     supplierID,
			ItemID:         itemID,
			PurchasePrice:  purchasePrice,
			StartDate:      startDate,
			RevisionReason: revisionReason,
		}

		if err := h.supplierService.AddItemPrice(&itemPrice); err != nil {
			return fmt.Errorf("%d行目 単価履歴登録エラー: %w", i+2, err)
		}
	}
	return nil
}
