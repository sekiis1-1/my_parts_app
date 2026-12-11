package handler

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"my_parts_app/internal/model"
	"my_parts_app/internal/service"
	"my_parts_app/internal/utils"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cockroachdb/errors"
	"gorm.io/gorm"
)

type CsvHandler struct {
	db              *gorm.DB
	categoryService service.CategoryService
	supplierService service.SupplierService
	// warehouseService service.WarehouseService
	employeeService service.EmployeeService
	itemService     service.ItemService
	// stockService     service.StockService
	// assetService     service.AssetService
	makerService         service.MakerService
	purchaseOrderService service.PurchaseOrderService
}

var errInvalidExportType = errors.New("無効なデータ種別です")

type csvImportResult struct {
	Status        string `json:"status"`
	Message       string `json:"message"`
	ImportedCount int    `json:"imported_count"`
	SkippedCount  int    `json:"skipped_count"`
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
	purchaseOrderService service.PurchaseOrderService,
) *CsvHandler {
	return &CsvHandler{
		categoryService: categoryService,
		supplierService: supplierService,
		// warehouseService: warehouseService,
		employeeService: employeeService,
		itemService:     itemService,
		// stockService:     stockService,
		// assetService:     assetService,
		makerService:         makerService,
		purchaseOrderService: purchaseOrderService,
	}
}

// SetDB はトランザクション制御に使用する *gorm.DB を設定します
func (h *CsvHandler) SetDB(db *gorm.DB) {
	h.db = db
}

func withServiceTx[T any](svc T, tx *gorm.DB) T {
	if tx == nil {
		return svc
	}
	if tc, ok := any(svc).(interface{ WithTx(*gorm.DB) T }); ok {
		return tc.WithTx(tx)
	}
	return svc
}

func (h *CsvHandler) withTx(tx *gorm.DB) *CsvHandler {
	if tx == nil {
		return h
	}
	return &CsvHandler{
		db:                   tx,
		categoryService:      withServiceTx(h.categoryService, tx),
		supplierService:      withServiceTx(h.supplierService, tx),
		employeeService:      withServiceTx(h.employeeService, tx),
		itemService:          withServiceTx(h.itemService, tx),
		makerService:         withServiceTx(h.makerService, tx),
		purchaseOrderService: withServiceTx(h.purchaseOrderService, tx),
	}
}

// csvRowReader はヘッダー行の列名から安全に値を取得するヘルパーです
type csvRowReader struct {
	row      []string
	colIndex map[string]int
}

func parseCSVRecords(rawBytes []byte) ([]string, [][]string, error) {
	// UTF-8 BOM除去処理
	content := bytes.TrimPrefix(rawBytes, []byte{0xEF, 0xBB, 0xBF})

	// UTF-8 妥当性検証（Shift-JIS 等による文字化け登録を防止）
	if !utf8.Valid(content) {
		return nil, nil, errors.New("UTF-8 以外の文字コード（Shift-JIS 等）のファイルは取り込めません。UTF-8 で保存し直してください")
	}

	reader := csv.NewReader(bytes.NewReader(content))
	reader.LazyQuotes = true    // クォート囲みの揺れを許容
	reader.FieldsPerRecord = -1 // 行ごとの列数不一致を許容

	records, err := reader.ReadAll()
	if err != nil {
		return nil, nil, errors.Wrap(err, "CSV解析エラー")
	}
	if len(records) <= 1 {
		return nil, nil, nil
	}
	return records[0], records[1:], nil
}

func (h *CsvHandler) dispatchImport(targetType string, header []string, dataRows [][]string) (*csvImportResult, error) {
	switch targetType {
	case "categories":
		return h.importCategories(header, dataRows)
	case "sub_categories":
		return h.importSubCategories(header, dataRows)
	case "small_categories":
		return h.importSmallCategories(header, dataRows)
	case "suppliers":
		return h.importSuppliers(header, dataRows)
	case "employees":
		return h.importEmployees(header, dataRows)
	case "makers":
		return h.importMakers(header, dataRows)
	case "items":
		return h.importItems(header, dataRows)
	case "supplier_items":
		return h.importSupplierItems(header, dataRows)
	case "item_prices":
		return h.importItemPrices(header, dataRows)
	case "purchase_orders":
		return h.importPurchaseOrders(header, dataRows)
	case "purchase_order_sites":
		return h.importPurchaseOrderSites(header, dataRows)
	case "purchase_order_items":
		return h.importPurchaseOrderItems(header, dataRows)
	default:
		return nil, errors.Errorf("指定されたデータ種別のインポートは未対応です: %s", targetType)
	}
}

func (h *CsvHandler) executeImport(targetType string, header []string, dataRows [][]string) (*csvImportResult, error) {
	if h.db == nil {
		return h.dispatchImport(targetType, header, dataRows)
	}

	var result *csvImportResult
	err := h.db.Transaction(func(tx *gorm.DB) error {
		txHandler := h.withTx(tx)
		res, txErr := txHandler.dispatchImport(targetType, header, dataRows)
		if txErr != nil {
			return txErr
		}
		result = res
		return nil
	})
	if err != nil {
		return nil, errors.Wrapf(err, "CSVインポートトランザクションエラー (type: %s)", targetType)
	}
	return result, nil
}

// ImportFromFile は指定されたCSVファイルを読み込み、targetType に応じてインポートを実行します
func (h *CsvHandler) ImportFromFile(targetType string, filePath string) error {
	rawBytes, err := os.ReadFile(filePath)
	if err != nil {
		return errors.Wrapf(err, "CSVファイル読み込み失敗 (%s)", filePath)
	}

	header, dataRows, err := parseCSVRecords(rawBytes)
	if err != nil {
		return errors.Wrap(err, filePath)
	}
	if len(dataRows) == 0 {
		// ヘッダーのみ・空ファイルの場合はスキップ
		return nil
	}

	res, err := h.executeImport(targetType, header, dataRows)
	if err != nil {
		return err
	}
	if res != nil && res.SkippedCount > 0 {
		log.Printf("[InitialCSV] %s (%s): %s", targetType, filePath, res.Message)
	}
	return nil
}

func newCSVRowReader(header []string, row []string) *csvRowReader {
	idxMap := make(map[string]int, len(header))
	for i, h := range header {
		trimmed := strings.TrimSpace(strings.TrimPrefix(h, "\uFEFF"))
		if trimmed != "" {
			idxMap[trimmed] = i
			idxMap[strings.ToLower(trimmed)] = i
		}
	}
	return &csvRowReader{
		row:      row,
		colIndex: idxMap,
	}
}

// Get は候補列名（日本語/英語）を優先検索し、見つからなければ fallbackIdx の列を返します
func (r *csvRowReader) Get(keys []string, fallbackIdx int) string {
	for _, k := range keys {
		if idx, ok := r.colIndex[k]; ok && idx < len(r.row) {
			return strings.TrimSpace(r.row[idx])
		}
		if idx, ok := r.colIndex[strings.ToLower(k)]; ok && idx < len(r.row) {
			return strings.TrimSpace(r.row[idx])
		}
	}
	if fallbackIdx >= 0 && fallbackIdx < len(r.row) {
		return strings.TrimSpace(r.row[fallbackIdx])
	}
	return ""
}

// HasColumn は指定した候補列名のいずれかがヘッダーに存在するかを返します
func (r *csvRowReader) HasColumn(keys []string) bool {
	for _, k := range keys {
		if _, ok := r.colIndex[k]; ok {
			return true
		}
		if _, ok := r.colIndex[strings.ToLower(k)]; ok {
			return true
		}
	}
	return false
}

func isAllEmptyRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func parseIntWithDefault(raw string, defaultVal int) (int, error) {
	cleaned := strings.TrimSpace(strings.ReplaceAll(raw, ",", ""))
	if cleaned == "" {
		return defaultVal, nil
	}
	v, err := strconv.Atoi(cleaned)
	if err != nil {
		return 0, errors.Wrapf(err, "数値変換エラー (%s)", raw)
	}
	return v, nil
}

func parseFloatWithDefault(raw string, defaultVal float64) (float64, error) {
	if strings.TrimSpace(raw) == "" {
		return defaultVal, nil
	}
	v, err := utils.ParseCurrencyString(raw)
	if err != nil {
		return 0, errors.Wrapf(err, "小数/金額変換エラー (%s)", raw)
	}
	return v, nil
}

func parseBoolFlexible(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "t", "yes", "y", "真", "はい":
		return true
	default:
		return false
	}
}

func parseNullableTime(raw string) (*time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	t, err := utils.ParseFlexibleDate(trimmed)
	if err != nil {
		return nil, errors.Wrapf(err, "日時変換エラー (%s)", trimmed)
	}
	return &t, nil
}

func formatTimePtr(t *time.Time, layout string) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.Format(layout)
}

func formatTimeVal(t time.Time, layout string) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(layout)
}

// writeTableCSV は指定されたデータ種別のCSV（UTF-8 BOM付き）を w に書き込みます
func (h *CsvHandler) writeTableCSV(w io.Writer, targetType string) error {
	// UTF-8 BOM の書き込み (Excelの文字化け対策)
	if _, err := w.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return errors.Wrapf(err, "UTF-8 BOM書き込みエラー (type: %s)", targetType)
	}

	writer := csv.NewWriter(w)
	var err error

	switch targetType {
	case "categories":
		var categories []model.Category
		categories, err = h.categoryService.GetAllCategories()
		if err == nil {
			_ = writer.Write([]string{"category_id", "category_name"})
			for _, c := range categories {
				_ = writer.Write([]string{c.CategoryID, c.CategoryName})
			}
		}

	case "sub_categories":
		var subCategories []model.SubCategory
		subCategories, err = h.categoryService.GetAllSubCategories()
		if err == nil {
			_ = writer.Write([]string{"sub_category_id", "category_id", "sub_category_name"})
			for _, sub := range subCategories {
				_ = writer.Write([]string{sub.SubCategoryID, sub.CategoryID, sub.SubCategoryName})
			}
		}

	case "small_categories":
		var smallCategories []model.SmallCategory
		smallCategories, err = h.categoryService.GetAllSmallCategories()
		if err == nil {
			_ = writer.Write([]string{"small_category_id", "sub_category_id", "small_category_name", "sort_num", "notes"})
			for _, sm := range smallCategories {
				_ = writer.Write([]string{
					sm.SmallCategoryID,
					sm.SubCategoryID,
					sm.SmallCategoryName,
					strconv.Itoa(sm.SortNum),
					sm.Notes,
				})
			}
		}

	case "suppliers":
		var suppliers []model.Supplier
		suppliers, err = h.supplierService.GetAllSuppliers()
		if err == nil {
			_ = writer.Write([]string{"supplier_id", "supplier_name", "contact_person", "phone", "email", "notes"})
			for _, s := range suppliers {
				_ = writer.Write([]string{
					s.SupplierID,
					s.SupplierName,
					s.ContactPerson,
					s.Phone,
					s.Email,
					s.Notes,
				})
			}
		}

	case "employees":
		var employees []model.Employee
		employees, err = h.employeeService.GetAllEmployees()
		if err == nil {
			_ = writer.Write([]string{"employee_id", "employee_name"})
			for _, e := range employees {
				_ = writer.Write([]string{e.EmployeeID, e.EmployeeName})
			}
		}

	case "makers":
		var makers []model.Maker
		makers, err = h.makerService.GetAllMakers()
		if err == nil {
			_ = writer.Write([]string{"maker_id", "maker_name"})
			for _, m := range makers {
				_ = writer.Write([]string{m.MakerID, m.MakerName})
			}
		}

	case "items":
		var items []model.Item
		items, err = h.itemService.GetAllItems()
		if err == nil {
			_ = writer.Write([]string{
				"item_id",
				"small_category_id",
				"item_type",
				"maker",
				"item_name",
				"item_number",
				"notes",
				"unit",
				"selling_price",
				"selling_price_updated_at",
				"reorder_point",
				"is_asset_managed",
				"created_at",
				"updated_at",
			})
			for _, item := range items {
				_ = writer.Write([]string{
					item.ItemID,
					item.SmallCategoryID,
					item.ItemType,
					item.Maker,
					item.ItemName,
					item.ItemNumber,
					item.Notes,
					item.Unit,
					fmt.Sprintf("%.2f", item.SellingPrice),
					formatTimePtr(item.SellingPriceUpdatedAt, "2006-01-02 15:04:05"),
					strconv.Itoa(item.ReorderPoint),
					strconv.FormatBool(item.IsAssetManaged),
					formatTimeVal(item.CreatedAt, "2006-01-02 15:04:05"),
					formatTimeVal(item.UpdatedAt, "2006-01-02 15:04:05"),
				})
			}
		}

	case "supplier_items":
		err = h.exportSupplierItems(writer)

	case "item_prices":
		err = h.exportItemPrices(writer)

	case "purchase_orders":
		err = h.exportPurchaseOrders(writer)

	case "purchase_order_sites":
		err = h.exportPurchaseOrderSites(writer)

	case "purchase_order_items":
		err = h.exportPurchaseOrderItems(writer)

	default:
		return errors.Wrapf(errInvalidExportType, "指定種別=%s", targetType)
	}

	if err != nil {
		return errors.Wrapf(err, "CSV出力データ取得エラー (type: %s)", targetType)
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return errors.Wrapf(err, "CSVフラッシュエラー (type: %s)", targetType)
	}
	return nil
}

// handleExportAllZip は全テーブルごとのCSVを1つのZIPアーカイブにまとめて返却します
func (h *CsvHandler) handleExportAllZip(w http.ResponseWriter, r *http.Request) {
	allTypes := []string{
		"categories",
		"sub_categories",
		"small_categories",
		"suppliers",
		"employees",
		"makers",
		"items",
		"supplier_items",
		"item_prices",
		"purchase_orders",
		"purchase_order_sites",
		"purchase_order_items",
	}

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)

	for _, t := range allTypes {
		var csvBuf bytes.Buffer
		if err := h.writeTableCSV(&csvBuf, t); err != nil {
			_ = zw.Close()
			writeInternalServerError(w, r, errors.Wrapf(err, "%s のCSV生成に失敗しました", t))
			return
		}

		entryWriter, err := zw.Create(fmt.Sprintf("%s.csv", t))
		if err != nil {
			_ = zw.Close()
			writeInternalServerError(w, r, errors.Wrapf(err, "ZIPエントリ作成に失敗しました (%s)", t))
			return
		}

		if _, err := entryWriter.Write(csvBuf.Bytes()); err != nil {
			_ = zw.Close()
			writeInternalServerError(w, r, errors.Wrapf(err, "ZIP書き込みに失敗しました (%s)", t))
			return
		}
	}

	if err := zw.Close(); err != nil {
		writeInternalServerError(w, r, errors.Wrap(err, "ZIPの完了処理に失敗しました"))
		return
	}

	fileName := fmt.Sprintf("all_tables_export_%s.zip", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileName))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(zipBuf.Bytes())
}

// HandleExport CSVエクスポート
func (h *CsvHandler) HandleExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
		return
	}
	targetType := r.URL.Query().Get("type")
	if targetType == "all" {
		h.handleExportAllZip(w, r)
		return
	}

	// エラー発生時にBOMやダウンロードヘッダーが先に出力されないよう、バッファ上で生成する
	var csvBuf bytes.Buffer
	if err := h.writeTableCSV(&csvBuf, targetType); err != nil {
		if errors.Is(err, errInvalidExportType) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeInternalServerError(w, r, err)
		return
	}

	fileName := fmt.Sprintf("%s_export.csv", targetType)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileName))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(csvBuf.Bytes())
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

	buf := new(bytes.Buffer)
	if _, err := io.Copy(buf, file); err != nil {
		http.Error(w, "ファイルの読み込みに失敗しました", http.StatusBadRequest)
		return
	}

	header, dataRows, err := parseCSVRecords(buf.Bytes())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if len(dataRows) == 0 {
		http.Error(w, "インポート対象のデータ行が存在しません (ヘッダー行のみ、または空ファイルです)", http.StatusBadRequest)
		return
	}

	res, err := h.executeImport(targetType, header, dataRows)
	if err != nil {
		if h.db != nil {
			http.Error(w, fmt.Sprintf("インポート失敗（全件ロールバックされました）: %v", err), http.StatusBadRequest)
			return
		}
		http.Error(w, fmt.Sprintf("インポート失敗: %v", err), http.StatusBadRequest)
		return
	}

	if res == nil {
		res = &csvImportResult{
			Status:  "success",
			Message: "CSVインポート処理が正常に完了しました",
		}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(res)
}

func (h *CsvHandler) exportSupplierItems(writer *csv.Writer) error {
	items, err := h.supplierService.GetAllSupplierItems()
	if err != nil {
		return err
	}

	_ = writer.Write([]string{
		"supplier_id",
		"item_id",
		"supplier_item_number",
		"lead_time_days",
		"min_order_qty",
		"packing_unit_qty",
		"is_primary",
		"latest_purchase_price",
	})

	for _, item := range items {
		_ = writer.Write([]string{
			item.SupplierID,
			item.ItemID,
			item.SupplierItemNumber,
			strconv.Itoa(item.LeadTimeDays),
			strconv.Itoa(item.MinOrderQty),
			strconv.Itoa(item.PackingUnitQty),
			strconv.FormatBool(item.IsPrimary),
			fmt.Sprintf("%.2f", item.LatestPurchasePrice),
		})
	}
	return nil
}

func (h *CsvHandler) exportItemPrices(writer *csv.Writer) error {
	prices, err := h.supplierService.GetAllItemPrices()
	if err != nil {
		return err
	}

	_ = writer.Write([]string{
		"price_id",
		"supplier_id",
		"item_id",
		"purchase_price",
		"start_date",
		"revision_reason",
		"created_at",
		"updated_at",
	})

	for _, p := range prices {
		_ = writer.Write([]string{
			strconv.Itoa(p.PriceID),
			p.SupplierID,
			p.ItemID,
			fmt.Sprintf("%.2f", p.PurchasePrice),
			formatTimeVal(p.StartDate, "2006-01-02"),
			p.RevisionReason,
			formatTimeVal(p.CreatedAt, "2006-01-02 15:04:05"),
			formatTimeVal(p.UpdatedAt, "2006-01-02 15:04:05"),
		})
	}
	return nil
}

func (h *CsvHandler) exportPurchaseOrders(writer *csv.Writer) error {
	orders, err := h.purchaseOrderService.GetAllOrders()
	if err != nil {
		return err
	}

	_ = writer.Write([]string{
		"order_id",
		"order_date",
		"supplier_id",
		"employee_id",
		"shipping_fee",
		"status",
		"notes",
		"created_at",
		"updated_at",
		"supplier_name",
		"employee_name",
	})

	for _, o := range orders {
		_ = writer.Write([]string{
			strconv.Itoa(o.OrderID),
			o.OrderDate,
			o.SupplierID,
			o.EmployeeID,
			fmt.Sprintf("%.2f", o.ShippingFee),
			o.Status,
			o.Notes,
			formatTimeVal(o.CreatedAt, "2006-01-02 15:04:05"),
			formatTimeVal(o.UpdatedAt, "2006-01-02 15:04:05"),
			o.SupplierName,
			o.EmployeeName,
		})
	}
	return nil
}

func (h *CsvHandler) exportPurchaseOrderSites(writer *csv.Writer) error {
	sites, err := h.purchaseOrderService.GetAllOrderSites()
	if err != nil {
		return err
	}

	_ = writer.Write([]string{
		"order_site_id",
		"order_id",
		"site_name",
		"assigned_employee_id",
		"created_at",
		"updated_at",
		"assigned_employee_name",
	})

	for _, s := range sites {
		if s.OrderSiteID == 0 {
			continue
		}
		_ = writer.Write([]string{
			strconv.Itoa(s.OrderSiteID),
			strconv.Itoa(s.OrderID),
			s.SiteName,
			s.AssignedEmployeeID,
			formatTimeVal(s.CreatedAt, "2006-01-02 15:04:05"),
			formatTimeVal(s.UpdatedAt, "2006-01-02 15:04:05"),
			s.AssignedEmployeeName,
		})
	}
	return nil
}

func (h *CsvHandler) exportPurchaseOrderItems(writer *csv.Writer) error {
	items, err := h.purchaseOrderService.GetAllOrderItems()
	if err != nil {
		return err
	}

	_ = writer.Write([]string{
		"order_item_id",
		"order_id",
		"order_site_id",
		"item_id",
		"quantity",
		"unit_price",
		"shipping_fee",
		"received_at",
		"shipped_at",
		"item_notes",
		"created_at",
		"updated_at",
		"maker",
		"item_name",
		"item_number",
		"unit",
	})

	for _, item := range items {
		siteIDStr := ""
		if item.OrderSiteID != nil {
			siteIDStr = strconv.Itoa(*item.OrderSiteID)
		}
		_ = writer.Write([]string{
			strconv.Itoa(item.OrderItemID),
			strconv.Itoa(item.OrderID),
			siteIDStr,
			item.ItemID,
			strconv.Itoa(item.Quantity),
			fmt.Sprintf("%.2f", item.UnitPrice),
			fmt.Sprintf("%.2f", item.ShippingFee),
			formatTimePtr(item.ReceivedAt, "2006-01-02 15:04:05"),
			formatTimePtr(item.ShippedAt, "2006-01-02 15:04:05"),
			item.ItemNotes,
			formatTimeVal(item.CreatedAt, "2006-01-02 15:04:05"),
			formatTimeVal(item.UpdatedAt, "2006-01-02 15:04:05"),
			item.Maker,
			item.ItemName,
			item.ItemNumber,
			item.Unit,
		})
	}
	return nil
}

func newImportSuccessResult(count int) *csvImportResult {
	return &csvImportResult{
		Status:        "success",
		Message:       fmt.Sprintf("CSVインポート処理が正常に完了しました（登録/更新: %d 件）", count),
		ImportedCount: count,
	}
}

// --- 独立マスタ別インポート処理 ---
func (h *CsvHandler) importCategories(header []string, rows [][]string) (*csvImportResult, error) {
	importedCount := 0
	for i, row := range rows {
		if isAllEmptyRow(row) {
			continue
		}
		rr := newCSVRowReader(header, row)
		cat := model.Category{
			CategoryID:   rr.Get([]string{"category_id", "カテゴリID"}, 0),
			CategoryName: rr.Get([]string{"category_name", "カテゴリ名"}, 1),
		}
		if err := h.categoryService.UpsertCategory(&cat); err != nil {
			return nil, errors.Wrapf(err, "%d行目 [%s] 登録エラー", i+2, cat.CategoryID)
		}
		importedCount++
	}
	return newImportSuccessResult(importedCount), nil
}

func (h *CsvHandler) importSubCategories(header []string, rows [][]string) (*csvImportResult, error) {
	importedCount := 0
	for i, row := range rows {
		if isAllEmptyRow(row) {
			continue
		}
		rr := newCSVRowReader(header, row)
		subCat := model.SubCategory{
			SubCategoryID:   rr.Get([]string{"sub_category_id", "中分類ID"}, 0),
			CategoryID:      rr.Get([]string{"category_id", "大分類ID"}, 1),
			SubCategoryName: rr.Get([]string{"sub_category_name", "中分類名"}, 2),
		}
		if err := h.categoryService.UpsertSubCategory(&subCat); err != nil {
			return nil, errors.Wrapf(err, "%d行目 [%s] 登録エラー", i+2, subCat.SubCategoryID)
		}
		importedCount++
	}
	return newImportSuccessResult(importedCount), nil
}

func (h *CsvHandler) importSmallCategories(header []string, rows [][]string) (*csvImportResult, error) {
	importedCount := 0
	for i, row := range rows {
		if isAllEmptyRow(row) {
			continue
		}
		rr := newCSVRowReader(header, row)
		sortNum, err := parseIntWithDefault(rr.Get([]string{"sort_num", "ソート順"}, 3), 0)
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		}
		smallCat := model.SmallCategory{
			SmallCategoryID:   rr.Get([]string{"small_category_id", "小分類ID"}, 0),
			SubCategoryID:     rr.Get([]string{"sub_category_id", "中分類ID"}, 1),
			SmallCategoryName: rr.Get([]string{"small_category_name", "小分類名"}, 2),
			SortNum:           sortNum,
			Notes:             rr.Get([]string{"notes", "備考"}, 4),
		}
		if err := h.categoryService.UpsertSmallCategory(&smallCat); err != nil {
			return nil, errors.Wrapf(err, "%d行目 [%s] 登録エラー", i+2, smallCat.SmallCategoryID)
		}
		importedCount++
	}
	return newImportSuccessResult(importedCount), nil
}

func (h *CsvHandler) importSuppliers(header []string, rows [][]string) (*csvImportResult, error) {
	importedCount := 0
	for i, row := range rows {
		if isAllEmptyRow(row) {
			continue
		}
		rr := newCSVRowReader(header, row)
		sup := model.Supplier{
			SupplierID:    rr.Get([]string{"supplier_id", "仕入先ID"}, 0),
			SupplierName:  rr.Get([]string{"supplier_name", "仕入先名"}, 1),
			ContactPerson: rr.Get([]string{"contact_person", "担当者名"}, 2),
			Phone:         rr.Get([]string{"phone", "電話番号"}, 3),
			Email:         rr.Get([]string{"email", "メールアドレス"}, 4),
			Notes:         rr.Get([]string{"notes", "備考", "住所"}, 5),
		}
		if err := h.supplierService.UpsertSupplier(&sup); err != nil {
			return nil, errors.Wrapf(err, "%d行目 [%s] 登録エラー", i+2, sup.SupplierID)
		}
		importedCount++
	}
	return newImportSuccessResult(importedCount), nil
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

func (h *CsvHandler) importEmployees(header []string, rows [][]string) (*csvImportResult, error) {
	importedCount := 0
	for i, row := range rows {
		if isAllEmptyRow(row) {
			continue
		}
		rr := newCSVRowReader(header, row)
		emp := model.Employee{
			EmployeeID:   rr.Get([]string{"employee_id", "従業員ID"}, 0),
			EmployeeName: rr.Get([]string{"employee_name", "従業員名"}, 1),
		}
		if err := h.employeeService.UpsertEmployee(&emp); err != nil {
			return nil, errors.Wrapf(err, "%d行目 [%s] 登録エラー", i+2, emp.EmployeeID)
		}
		importedCount++
	}
	return newImportSuccessResult(importedCount), nil
}

func (h *CsvHandler) importMakers(header []string, rows [][]string) (*csvImportResult, error) {
	importedCount := 0
	for i, row := range rows {
		if isAllEmptyRow(row) {
			continue
		}
		rr := newCSVRowReader(header, row)
		makerID := rr.Get([]string{"maker_id", "メーカーID"}, 0)
		makerName := rr.Get([]string{"maker_name", "メーカー名"}, 1)
		m := model.Maker{MakerID: makerID, MakerName: makerName}
		if err := h.makerService.UpsertMaker(&m); err != nil {
			return nil, errors.Wrapf(err, "%d行目 [%s] 登録エラー", i+2, makerID)
		}
		importedCount++
	}
	return newImportSuccessResult(importedCount), nil
}

func (h *CsvHandler) importItems(header []string, rows [][]string) (*csvImportResult, error) {
	existingItems, err := h.itemService.GetAllItems()
	if err != nil {
		return nil, errors.Wrap(err, "既存品目マスタの取得に失敗しました")
	}

	var validSmallCategories map[string]struct{}
	if h.categoryService != nil {
		smallCats, scErr := h.categoryService.GetAllSmallCategories()
		if scErr != nil {
			return nil, errors.Wrap(scErr, "小分類マスタの取得に失敗しました")
		}
		if len(smallCats) > 0 {
			validSmallCategories = make(map[string]struct{}, len(smallCats))
			for _, sc := range smallCats {
				validSmallCategories[utils.NormalizeText(sc.SmallCategoryID)] = struct{}{}
			}
		}
	}

	type csvItemUpserter interface {
		UpsertItemFromCSV(item *model.Item) error
	}
	csvUpserter, hasCSVUpserter := h.itemService.(csvItemUpserter)

	var skippedMessages []string
	importedCount := 0

	for i, row := range rows {
		if isAllEmptyRow(row) {
			continue
		}
		rr := newCSVRowReader(header, row)

		rawName := rr.Get([]string{"item_name", "品名"}, 4)
		rawNumber := rr.Get([]string{"item_number", "型式"}, 5)
		normName := utils.NormalizeItemName(rawName)
		normNumber := utils.NormalizeText(rawNumber)

		if normName == "" && normNumber == "" {
			continue
		}
		if rr.Get([]string{"item_id"}, 0) == "item_id" || utils.NormalizeText(rawName) == "品名" {
			continue
		}

		itemID := utils.NormalizeText(rr.Get([]string{"item_id", "品目コード"}, 0))

		// 品名・型式の両方が既存品目と重複する場合は無視して次行へ
		if dup := findDuplicateItem(existingItems, itemID, normName, normNumber); dup != nil {
			skippedMessages = append(skippedMessages, fmt.Sprintf(
				"%d行目: 品名[%s] / 型式[%s] (既存ID: %s)",
				i+2,
				dup.ItemName,
				dup.ItemNumber,
				dup.ItemID,
			))
			continue
		}

		smallCategoryID := utils.DefaultIfEmpty(utils.NormalizeText(rr.Get([]string{"small_category_id", "小分類ID"}, 1)), "NOT")
		if validSmallCategories != nil {
			if _, ok := validSmallCategories[smallCategoryID]; !ok {
				return nil, errors.Errorf("%d行目: 存在しない小分類IDです [%s]", i+2, smallCategoryID)
			}
		}
		itemType := utils.DefaultIfEmpty(rr.Get([]string{"item_type", "品目タイプ"}, 2), "PARTS")

		rawMaker := rr.Get([]string{"maker", "メーカー"}, 3)
		verifiedMakerName, err := h.makerService.ValidateAndGetMakerName(rawMaker)
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目: メーカー名検証エラー [%s]", i+2, rawMaker)
		}

		hasPurchasePriceCol := rr.HasColumn([]string{"purchase_price", "仕入値"})
		var purchasePrice float64
		if hasPurchasePriceCol {
			rawPurchaseStr := rr.Get([]string{"purchase_price", "仕入値"}, -1)
			purchasePrice, err = parseFloatWithDefault(rawPurchaseStr, 0.0)
			if err != nil {
				return nil, errors.Wrapf(err, "%d行目", i+2)
			}
			if purchasePrice < 0 {
				return nil, errors.Errorf("%d行目: 仕入値は0以上で指定してください", i+2)
			}
		}

		// 仕入先列はエクスポートCSVの created_at 等と衝突しないよう fallbackIdx=-1 で取得し、
		// 仕入先が明示された場合、または仕入値が設定されている場合のみ検証・補完を行う
		rawSupplier := rr.Get([]string{"supplier_name", "仕入先名", "supplier_id", "仕入先ID"}, -1)
		var supplierID string
		if rawSupplier != "" || purchasePrice > 0 {
			supplierID, err = h.supplierService.ValidateAndGetSupplierID(rawSupplier)
			if err != nil {
				return nil, errors.Wrapf(err, "%d行目: 仕入先検証エラー [%s]", i+2, rawSupplier)
			}
		}

		notes := rr.Get([]string{"notes", "補足", "備考"}, 6)
		unit := utils.DefaultIfEmpty(rr.Get([]string{"unit", "単位"}, 7), "個")

		var sellingPrice float64
		if rawSelling := rr.Get([]string{"selling_price", "売価"}, -1); rawSelling != "" {
			sellingPrice, err = parseFloatWithDefault(rawSelling, 0.0)
			if err != nil {
				return nil, errors.Wrapf(err, "%d行目", i+2)
			}
		} else if hasPurchasePriceCol {
			sellingPrice = math.Round(purchasePrice * 1.7)
		}

		var sellingPriceUpdatedAt time.Time
		if rawDate := rr.Get([]string{"selling_price_updated_at", "売価更新日", "仕入値更新日"}, 9); rawDate != "" {
			if rawDate == "0000-00-00" || strings.HasPrefix(rawDate, "0000-") || strings.HasPrefix(rawDate, "0000/") {
				return nil, errors.Errorf("%d行目: 無効な売価更新日です [%s]", i+2, rawDate)
			}
			parsedDate, err := utils.ParseFlexibleDate(rawDate)
			if err != nil {
				return nil, errors.Wrapf(err, "%d行目: 日付パースエラー [%s]", i+2, rawDate)
			}
			if parsedDate.IsZero() || parsedDate.Year() < 1900 {
				return nil, errors.Errorf("%d行目: 無効な売価更新日です [%s]", i+2, rawDate)
			}
			sellingPriceUpdatedAt = parsedDate
		} else {
			now := time.Now()
			sellingPriceUpdatedAt = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
		}

		reorderPoint, err := parseIntWithDefault(rr.Get([]string{"reorder_point", "発注点"}, 10), 0)
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		}

		isAssetManaged := parseBoolFlexible(rr.Get([]string{"is_asset_managed", "個体管理対象"}, 11))

		// item_id が空欄の場合は型式による既存上書きを行わず新規採番する
		if itemID == "" {
			nextID, err := h.itemService.GenerateNextItemID(smallCategoryID)
			if err != nil {
				return nil, errors.Wrapf(err, "%d行目: 採番エラー", i+2)
			}
			itemID = nextID
		}

		item := model.Item{
			ItemID:                itemID,
			SmallCategoryID:       smallCategoryID,
			ItemType:              itemType,
			Maker:                 verifiedMakerName,
			ItemName:              normName,
			ItemNumber:            normNumber,
			Notes:                 notes,
			Unit:                  unit,
			SellingPrice:          sellingPrice,
			SellingPriceUpdatedAt: &sellingPriceUpdatedAt,
			ReorderPoint:          reorderPoint,
			IsAssetManaged:        isAssetManaged,
		}
		if createdAt, err := parseNullableTime(rr.Get([]string{"created_at"}, -1)); err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		} else if createdAt != nil {
			item.CreatedAt = *createdAt
		}
		if updatedAt, err := parseNullableTime(rr.Get([]string{"updated_at"}, -1)); err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		} else if updatedAt != nil {
			item.UpdatedAt = *updatedAt
		}

		var upsertErr error
		if hasCSVUpserter {
			upsertErr = csvUpserter.UpsertItemFromCSV(&item)
		} else {
			upsertErr = h.itemService.UpsertItem(&item)
		}
		if upsertErr != nil {
			if isDuplicateItemError(upsertErr) {
				skippedMessages = append(skippedMessages, fmt.Sprintf(
					"%d行目: 品名[%s] / 型式[%s] (%v)",
					i+2,
					item.ItemName,
					item.ItemNumber,
					upsertErr,
				))
				continue
			}
			return nil, errors.Wrapf(upsertErr, "%d行目 [%s] 品目登録エラー", i+2, item.ItemID)
		}

		// 同一CSV内での後続行との重複も検知できるようメモリ上の既存リストへ追加
		existingItems = append(existingItems, item)
		importedCount++

		if purchasePrice > 0 {
			supplierItem := model.SupplierItem{
				SupplierID:         supplierID,
				ItemID:             itemID,
				SupplierItemNumber: normNumber,
				IsPrimary:          true,
				MinOrderQty:        1,
				PackingUnitQty:     1,
			}
			if err := h.supplierService.UpsertSupplierItem(&supplierItem); err != nil {
				return nil, errors.Wrapf(err, "%d行目 [%s] 取扱設定登録エラー", i+2, itemID)
			}

			itemPrice := model.ItemPrice{
				SupplierID:     supplierID,
				ItemID:         itemID,
				PurchasePrice:  purchasePrice,
				StartDate:      sellingPriceUpdatedAt,
				RevisionReason: "CSV一括インポート初期登録",
			}
			if err := h.supplierService.AddItemPrice(&itemPrice); err != nil {
				return nil, errors.Wrapf(err, "%d行目 [%s] 単価履歴登録エラー", i+2, itemID)
			}
		}
	}

	if len(skippedMessages) > 0 {
		return &csvImportResult{
			Status: "warning",
			Message: fmt.Sprintf(
				"重複品目のため %d 件を無視しました（登録完了: %d 件）:\n%s",
				len(skippedMessages),
				importedCount,
				strings.Join(skippedMessages, "\n"),
			),
			ImportedCount: importedCount,
			SkippedCount:  len(skippedMessages),
		}, nil
	}

	return newImportSuccessResult(importedCount), nil
}

func (h *CsvHandler) importSupplierItems(header []string, rows [][]string) (*csvImportResult, error) {
	importedCount := 0
	for i, row := range rows {
		if isAllEmptyRow(row) {
			continue
		}
		rr := newCSVRowReader(header, row)

		supplierID := rr.Get([]string{"supplier_id", "仕入先ID"}, 0)
		itemID := rr.Get([]string{"item_id", "品目コード"}, 1)
		if supplierID == "" && itemID == "" {
			continue
		}
		if supplierID == "" || itemID == "" {
			return nil, errors.Errorf("%d行目: 仕入先IDと品目コードは共に必須です", i+2)
		}

		leadTimeDays, err := parseIntWithDefault(rr.Get([]string{"lead_time_days", "標準納入日数"}, 3), 0)
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		}
		minOrderQty, err := parseIntWithDefault(rr.Get([]string{"min_order_qty", "最小発注数量"}, 4), 0)
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		}
		packingUnitQty, err := parseIntWithDefault(rr.Get([]string{"packing_unit_qty", "梱包単位数量"}, 5), 0)
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		}
		latestPrice, err := parseFloatWithDefault(rr.Get([]string{"latest_purchase_price", "初期仕入単価", "最終取扱単価"}, 7), 0.0)
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		}
		if latestPrice < 0 {
			return nil, errors.Errorf("%d行目: 仕入単価は0以上で指定してください", i+2)
		}

		supplierItem := model.SupplierItem{
			SupplierID:          supplierID,
			ItemID:              itemID,
			SupplierItemNumber:  rr.Get([]string{"supplier_item_number", "仕入先品番"}, 2),
			LeadTimeDays:        leadTimeDays,
			MinOrderQty:         minOrderQty,
			PackingUnitQty:      packingUnitQty,
			IsPrimary:           parseBoolFlexible(rr.Get([]string{"is_primary", "メイン仕入先フラグ"}, 6)),
			LatestPurchasePrice: latestPrice,
		}

		// 再インポート時に単価履歴(item_prices)へ現在時刻のレコードが重複追加されないよう取扱設定のみ更新する
		if err := h.supplierService.UpsertSupplierItemOnly(&supplierItem); err != nil {
			return nil, errors.Wrapf(err, "%d行目 [%s - %s] DB登録エラー", i+2, supplierID, itemID)
		}
		importedCount++
	}
	return newImportSuccessResult(importedCount), nil
}

func (h *CsvHandler) importItemPrices(header []string, rows [][]string) (*csvImportResult, error) {
	importedCount := 0
	for i, row := range rows {
		if isAllEmptyRow(row) {
			continue
		}
		rr := newCSVRowReader(header, row)

		supplierID := rr.Get([]string{"supplier_id", "仕入先ID"}, 1)
		itemID := rr.Get([]string{"item_id", "品目コード"}, 2)
		if supplierID == "" && itemID == "" {
			continue
		}
		if supplierID == "" || itemID == "" {
			return nil, errors.Errorf("%d行目: 仕入先IDと品目コードは共に必須です", i+2)
		}

		priceID, err := parseIntWithDefault(rr.Get([]string{"price_id", "単価履歴ID"}, 0), 0)
		if err != nil || priceID < 0 {
			return nil, errors.Errorf("%d行目: 単価履歴IDが不正です", i+2)
		}
		purchasePrice, err := parseFloatWithDefault(rr.Get([]string{"purchase_price", "仕入単価"}, 3), 0.0)
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		}

		rawStartDate := rr.Get([]string{"start_date", "適用開始日"}, 4)
		if rawStartDate == "" {
			return nil, errors.Errorf("%d行目: 適用開始日(start_date)は必須です", i+2)
		}
		parsedStartDate, err := utils.ParseFlexibleDate(rawStartDate)
		if err != nil || parsedStartDate.IsZero() || parsedStartDate.Year() < 1900 {
			return nil, errors.Errorf("%d行目: 適用開始日の形式が不正です [%s]", i+2, rawStartDate)
		}
		startDate := time.Date(parsedStartDate.Year(), parsedStartDate.Month(), parsedStartDate.Day(), 0, 0, 0, 0, time.Local)

		itemPrice := model.ItemPrice{
			PriceID:        priceID,
			SupplierID:     supplierID,
			ItemID:         itemID,
			PurchasePrice:  purchasePrice,
			StartDate:      startDate,
			RevisionReason: rr.Get([]string{"revision_reason", "改定理由"}, 5),
		}
		if createdAt, err := parseNullableTime(rr.Get([]string{"created_at"}, -1)); err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		} else if createdAt != nil {
			itemPrice.CreatedAt = *createdAt
		}
		if updatedAt, err := parseNullableTime(rr.Get([]string{"updated_at"}, -1)); err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		} else if updatedAt != nil {
			itemPrice.UpdatedAt = *updatedAt
		}

		if err := h.supplierService.UpsertItemPriceFromCSV(&itemPrice); err != nil {
			return nil, errors.Wrapf(err, "%d行目 単価履歴登録エラー", i+2)
		}
		importedCount++
	}
	return newImportSuccessResult(importedCount), nil
}

func (h *CsvHandler) importPurchaseOrders(header []string, rows [][]string) (*csvImportResult, error) {
	importedCount := 0
	for i, row := range rows {
		if isAllEmptyRow(row) {
			continue
		}
		rr := newCSVRowReader(header, row)

		orderID, err := parseIntWithDefault(rr.Get([]string{"order_id", "発注ID"}, 0), 0)
		if err != nil || orderID < 0 {
			return nil, errors.Errorf("%d行目: 発注IDが不正です", i+2)
		}
		shippingFee, err := parseFloatWithDefault(rr.Get([]string{"shipping_fee", "送料"}, 4), 0.0)
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		}

		po := model.PurchaseOrder{
			OrderID:     orderID,
			OrderDate:   rr.Get([]string{"order_date", "発注日時"}, 1),
			SupplierID:  rr.Get([]string{"supplier_id", "仕入先ID"}, 2),
			EmployeeID:  rr.Get([]string{"employee_id", "担当者ID"}, 3),
			ShippingFee: shippingFee,
			Status:      utils.DefaultIfEmpty(rr.Get([]string{"status", "発注状態"}, 5), "ORDERED"),
			Notes:       rr.Get([]string{"notes", "発注備考", "備考"}, 6),
		}
		if createdAt, err := parseNullableTime(rr.Get([]string{"created_at"}, 7)); err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		} else if createdAt != nil {
			po.CreatedAt = *createdAt
		}
		if updatedAt, err := parseNullableTime(rr.Get([]string{"updated_at"}, 8)); err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		} else if updatedAt != nil {
			po.UpdatedAt = *updatedAt
		}

		if err := h.purchaseOrderService.UpsertOrderFromCSV(&po); err != nil {
			return nil, errors.Wrapf(err, "%d行目 発注ヘッダー登録エラー", i+2)
		}
		importedCount++
	}
	return newImportSuccessResult(importedCount), nil
}

func (h *CsvHandler) importPurchaseOrderSites(header []string, rows [][]string) (*csvImportResult, error) {
	importedCount := 0
	for i, row := range rows {
		if isAllEmptyRow(row) {
			continue
		}
		rr := newCSVRowReader(header, row)

		orderSiteID, err := parseIntWithDefault(rr.Get([]string{"order_site_id", "現場グループID"}, 0), 0)
		if err != nil || orderSiteID < 0 {
			return nil, errors.Errorf("%d行目: 現場グループIDが不正です", i+2)
		}
		orderID, err := parseIntWithDefault(rr.Get([]string{"order_id", "発注ID"}, 1), 0)
		if err != nil || orderID <= 0 {
			return nil, errors.Errorf("%d行目: 有効な発注ID(order_id)を指定してください", i+2)
		}

		site := model.PurchaseOrderSite{
			OrderSiteID:        orderSiteID,
			OrderID:            orderID,
			SiteName:           rr.Get([]string{"site_name", "現場名"}, 2),
			AssignedEmployeeID: rr.Get([]string{"assigned_employee_id", "現場担当者ID"}, 3),
		}
		if createdAt, err := parseNullableTime(rr.Get([]string{"created_at"}, 4)); err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		} else if createdAt != nil {
			site.CreatedAt = *createdAt
		}
		if updatedAt, err := parseNullableTime(rr.Get([]string{"updated_at"}, 5)); err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		} else if updatedAt != nil {
			site.UpdatedAt = *updatedAt
		}

		if err := h.purchaseOrderService.UpsertOrderSiteFromCSV(&site); err != nil {
			return nil, errors.Wrapf(err, "%d行目 発注現場登録エラー", i+2)
		}
		importedCount++
	}
	return newImportSuccessResult(importedCount), nil
}

func (h *CsvHandler) importPurchaseOrderItems(header []string, rows [][]string) (*csvImportResult, error) {
	importedCount := 0
	for i, row := range rows {
		if isAllEmptyRow(row) {
			continue
		}
		rr := newCSVRowReader(header, row)

		orderItemID, err := parseIntWithDefault(rr.Get([]string{"order_item_id", "明細ID"}, 0), 0)
		if err != nil || orderItemID < 0 {
			return nil, errors.Errorf("%d行目: 明細IDが不正です", i+2)
		}
		orderID, err := parseIntWithDefault(rr.Get([]string{"order_id", "発注ID"}, 1), 0)
		if err != nil || orderID <= 0 {
			return nil, errors.Errorf("%d行目: 有効な発注ID(order_id)を指定してください", i+2)
		}

		var orderSiteIDPtr *int
		if siteRaw := rr.Get([]string{"order_site_id", "現場グループID"}, 2); siteRaw != "" {
			sid, err := parseIntWithDefault(siteRaw, 0)
			if err != nil || sid < 0 {
				return nil, errors.Errorf("%d行目: 現場グループIDが不正です", i+2)
			}
			if sid > 0 {
				orderSiteIDPtr = &sid
			}
		}

		qty, err := parseIntWithDefault(rr.Get([]string{"quantity", "数量"}, 4), 0)
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		}
		unitPrice, err := parseFloatWithDefault(rr.Get([]string{"unit_price", "単価"}, 5), 0.0)
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		}
		shippingFee, err := parseFloatWithDefault(rr.Get([]string{"shipping_fee", "送料"}, 6), 0.0)
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		}
		receivedAt, err := parseNullableTime(rr.Get([]string{"received_at", "入荷日時"}, 7))
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		}
		shippedAt, err := parseNullableTime(rr.Get([]string{"shipped_at", "発送日時"}, 8))
		if err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		}

		poi := model.PurchaseOrderItem{
			OrderItemID: orderItemID,
			OrderID:     orderID,
			OrderSiteID: orderSiteIDPtr,
			ItemID:      rr.Get([]string{"item_id", "品目ID"}, 3),
			Quantity:    qty,
			UnitPrice:   unitPrice,
			ShippingFee: shippingFee,
			ReceivedAt:  receivedAt,
			ShippedAt:   shippedAt,
			ItemNotes:   rr.Get([]string{"item_notes", "備考"}, 9),
			Maker:       rr.Get([]string{"maker", "メーカー"}, -1),
			ItemName:    rr.Get([]string{"item_name", "品名"}, -1),
			ItemNumber:  rr.Get([]string{"item_number", "型式"}, -1),
			Unit:        rr.Get([]string{"unit", "単位"}, -1),
		}
		if createdAt, err := parseNullableTime(rr.Get([]string{"created_at"}, 10)); err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		} else if createdAt != nil {
			poi.CreatedAt = *createdAt
		}
		if updatedAt, err := parseNullableTime(rr.Get([]string{"updated_at"}, 11)); err != nil {
			return nil, errors.Wrapf(err, "%d行目", i+2)
		} else if updatedAt != nil {
			poi.UpdatedAt = *updatedAt
		}

		if err := h.purchaseOrderService.UpsertOrderItemFromCSV(&poi); err != nil {
			return nil, errors.Wrapf(err, "%d行目 発注明細登録エラー", i+2)
		}
		importedCount++
	}
	return newImportSuccessResult(importedCount), nil
}

// isDuplicateItemError は UpsertItem が返す品名・型式重複エラーかどうかを判定します
func isDuplicateItemError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "が同一の品目がすでに存在します")
}

// findDuplicateItem は品名・型式の両方が既存品目と一致するレコードを返します
func findDuplicateItem(existingList []model.Item, targetItemID, rawOrNormName, normNumber string) *model.Item {
	candidatesName := map[string]struct{}{
		utils.NormalizeItemName(rawOrNormName): {},
		utils.NormalizeText(rawOrNormName):     {},
	}
	normNum := utils.NormalizeText(normNumber)

	for i := range existingList {
		existing := &existingList[i]
		if targetItemID != "" && existing.ItemID == targetItemID {
			continue
		}
		existingNumber := utils.NormalizeText(existing.ItemNumber)
		if existingNumber != normNum {
			continue
		}

		existingNames := []string{
			utils.NormalizeItemName(existing.ItemName),
			utils.NormalizeText(existing.ItemName),
		}
		for _, en := range existingNames {
			if _, ok := candidatesName[en]; ok {
				return existing
			}
		}
	}
	return nil
}
