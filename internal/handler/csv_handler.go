package handler

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"my_parts_app/internal/model"
	"my_parts_app/internal/service"
	"net/http"
	"strconv"
)

type CsvHandler struct {
	categoryService  service.CategoryService
	supplierService  service.SupplierService
	warehouseService service.WarehouseService
	employeeService  service.EmployeeService
	itemService      service.ItemService
	stockService     service.StockService
	assetService     service.AssetService
}

func NewCsvHandler(
	categoryService service.CategoryService,
	supplierService service.SupplierService,
	warehouseService service.WarehouseService,
	employeeService service.EmployeeService,
	itemService service.ItemService,
	stockService service.StockService,
	assetService service.AssetService,
) *CsvHandler {
	return &CsvHandler{
		categoryService:  categoryService,
		supplierService:  supplierService,
		warehouseService: warehouseService,
		employeeService:  employeeService,
		itemService:      itemService,
		stockService:     stockService,
		assetService:     assetService,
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
	// --- 独立マスタのエクスポート ---
	case "categories":
		categories, err := h.categoryService.GetAllCategories()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writer.Write([]string{"カテゴリID", "カテゴリ名"})
		for _, c := range categories {
			writer.Write([]string{c.CategoryID, c.CategoryName})
		}

	// --- 中分類マスタ エクスポート ---
	case "sub_categories":
		subCategories, err := h.categoryService.GetAllSubCategories()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writer.Write([]string{"中分類ID", "大分類ID", "中分類名"})
		for _, sub := range subCategories {
			writer.Write([]string{sub.SubCategoryID, sub.CategoryID, sub.SubCategoryName})
		}

	// --- 小分類マスタ エクスポート ---
	case "small_categories":
		smallCategories, err := h.categoryService.GetAllSmallCategories()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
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

	case "suppliers":
		suppliers, err := h.supplierService.GetAllSuppliers()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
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

	case "warehouses":
		warehouses, err := h.warehouseService.GetAllWarehouses()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writer.Write([]string{"倉庫ID", "倉庫名"})
		for _, wHouse := range warehouses {
			writer.Write([]string{
				wHouse.WarehouseID,
				wHouse.WarehouseName,
			})
		}

	case "employees":
		employees, err := h.employeeService.GetAllEmployees()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writer.Write([]string{"従業員ID", "従業員名"})
		for _, e := range employees {
			writer.Write([]string{e.EmployeeID, e.EmployeeName})
		}

	// --- 既存の出力処理 ---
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

// HandleImport CSVインポート処理
func (h *CsvHandler) HandleImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
		return
	}

	targetType := r.FormValue("type")
	if targetType == "" {
		http.Error(w, "対象データ種別(type)が指定されていません", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "ファイルの読み込みに失敗しました", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// UTF-8 BOM除去処理
	buf := new(bytes.Buffer)
	if _, err := io.Copy(buf, file); err != nil {
		http.Error(w, "ファイルの読み込みエラー: "+err.Error(), http.StatusInternalServerError)
		return
	}
	content := bytes.TrimPrefix(buf.Bytes(), []byte{0xEF, 0xBB, 0xBF})

	reader := csv.NewReader(bytes.NewReader(content))
	records, err := reader.ReadAll()
	if err != nil {
		http.Error(w, "CSV解析エラー: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(records) <= 1 {
		http.Error(w, "インポート対象のデータ行が存在しません", http.StatusBadRequest)
		return
	}

	// ヘッダー行を除くデータ行
	dataRows := records[1:]

	switch targetType {
	case "categories":
		err = h.importCategories(dataRows)
	case "sub_categories": // 【追加】
		err = h.importSubCategories(dataRows)
	case "small_categories": // 【追加】
		err = h.importSmallCategories(dataRows)
	case "suppliers":
		err = h.importSuppliers(dataRows)
	case "warehouses":
		err = h.importWarehouses(dataRows)
	case "employees":
		err = h.importEmployees(dataRows)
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

func (h *CsvHandler) importWarehouses(rows [][]string) error {
	for i, row := range rows {
		if len(row) < 1 {
			return fmt.Errorf("%d行目: 列数が不足しています", i+2)
		}
		wh := model.Warehouse{
			WarehouseID:   row[0],
			WarehouseName: row[1],
		}

		if err := h.warehouseService.UpsertWarehouse(&wh); err != nil {
			return fmt.Errorf("%d行目 [%s] 登録エラー: %w", i+2, wh.WarehouseID, err)
		}
	}
	return nil
}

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
