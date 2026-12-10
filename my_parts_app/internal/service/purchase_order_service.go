package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/utils"
	"strings"
	"time"

	"github.com/cockroachdb/errors"
	"gorm.io/gorm"
)

var (
	// ErrInvalidPurchaseOrderInput は入力値不正を示すエラーです
	ErrInvalidPurchaseOrderInput = errors.New("invalid purchase order input")
	// ErrPurchaseOrderNotFound は対象の発注・明細が見つからないことを示すエラーです
	ErrPurchaseOrderNotFound = errors.New("purchase order not found")
	// ErrPurchaseOrderConflict は現在ステータスと競合する操作（二重入荷・キャンセル済み入荷等）を示すエラーです
	ErrPurchaseOrderConflict = errors.New("purchase order conflict")
)

type purchaseOrderAppError struct {
	kind    error
	message string
}

func (e *purchaseOrderAppError) Error() string { return e.message }
func (e *purchaseOrderAppError) Unwrap() error { return e.kind }

func newPOError(kind error, message string) error {
	return errors.WithStack(&purchaseOrderAppError{kind: kind, message: message})
}

type PurchaseOrderService interface {
	SetMasterServices(supplierSvc SupplierService, makerSvc MakerService, itemSvc ItemService)
	CreateOrder(order *model.PurchaseOrder) error
	CreateBulkOrders(input *model.BulkCreatePurchaseOrderInput) ([]*model.PurchaseOrder, error)
	CreateIntegratedOrder(input *model.IntegratedCreatePurchaseOrderInput) (*model.PurchaseOrder, error)
	CreateIntegratedBulkOrders(input *model.IntegratedBulkCreatePurchaseOrderInput) ([]*model.PurchaseOrder, error)
	UpdateOrder(orderID int, input *model.PurchaseOrder) (*model.PurchaseOrder, error)
	CancelOrder(orderID int) error
	GetOrderByID(orderID int) (*model.PurchaseOrder, error)
	GetAllOrders() ([]model.PurchaseOrder, error)
	GetAllOrderSites() ([]model.PurchaseOrderSite, error)
	GetAllOrderItems() ([]model.PurchaseOrderItem, error)
	ReceiveOrderItem(orderID, orderItemID int, warehouseID, employeeID string) error
	UpsertOrderFromCSV(order *model.PurchaseOrder) error
	UpsertOrderSiteFromCSV(site *model.PurchaseOrderSite) error
	UpsertOrderItemFromCSV(item *model.PurchaseOrderItem) error
}

type purchaseOrderService struct {
	poRepo          repository.PurchaseOrderRepository
	itemRepo        repository.ItemRepository
	supplierService SupplierService
	makerService    MakerService
	itemService     ItemService
	// stockRepo repository.StockRepository
}

// func NewPurchaseOrderService(poRepo repository.PurchaseOrderRepository, stockRepo repository.StockRepository) PurchaseOrderService {
// 	return &purchaseOrderService{
// 		poRepo: poRepo,
// 		// stockRepo: stockRepo,
// 	}
// }

func NewPurchaseOrderService(poRepo repository.PurchaseOrderRepository, itemRepo ...repository.ItemRepository) PurchaseOrderService {
	var ir repository.ItemRepository
	if len(itemRepo) > 0 {
		ir = itemRepo[0]
	}
	return &purchaseOrderService{
		poRepo:   poRepo,
		itemRepo: ir,
	}
}

// SetMasterServices は統合トランザクション登録で使用するマスタサービスを設定します
func (s *purchaseOrderService) SetMasterServices(supplierSvc SupplierService, makerSvc MakerService, itemSvc ItemService) {
	s.supplierService = supplierSvc
	s.makerService = makerSvc
	s.itemService = itemSvc
}

// WithTx はトランザクションをバインドしたサービスを返します
func (s *purchaseOrderService) WithTx(tx *gorm.DB) PurchaseOrderService {
	if tx == nil {
		return s
	}
	poRepo := s.poRepo
	if tc, ok := s.poRepo.(interface{ WithTx(*gorm.DB) repository.PurchaseOrderRepository }); ok {
		poRepo = tc.WithTx(tx)
	}
	itemRepo := s.itemRepo
	if tc, ok := s.itemRepo.(interface{ WithTx(*gorm.DB) repository.ItemRepository }); ok {
		itemRepo = tc.WithTx(tx)
	}
	supplierSvc := s.supplierService
	if tc, ok := s.supplierService.(interface{ WithTx(*gorm.DB) SupplierService }); ok {
		supplierSvc = tc.WithTx(tx)
	}
	makerSvc := s.makerService
	if tc, ok := s.makerService.(interface{ WithTx(*gorm.DB) MakerService }); ok {
		makerSvc = tc.WithTx(tx)
	}
	itemSvc := s.itemService
	if tc, ok := s.itemService.(interface{ WithTx(*gorm.DB) ItemService }); ok {
		itemSvc = tc.WithTx(tx)
	}
	return &purchaseOrderService{
		poRepo:          poRepo,
		itemRepo:        itemRepo,
		supplierService: supplierSvc,
		makerService:    makerSvc,
		itemService:     itemSvc,
	}
}

// CreateOrder 単一の発注登録処理（三層構造対応）
func (s *purchaseOrderService) CreateOrder(order *model.PurchaseOrder) error {
	if order == nil {
		return newPOError(ErrInvalidPurchaseOrderInput, "発注データが指定されていません")
	}

	// ID・備考・ステータスのトリミングとデフォルト補完
	utils.TrimStrings(&order.SupplierID, &order.EmployeeID, &order.Notes, &order.OrderDate, &order.Status)
	order.SupplierID = utils.NormalizeText(order.SupplierID)
	order.EmployeeID = utils.NormalizeText(order.EmployeeID)
	order.Status = strings.ToUpper(utils.DefaultIfEmpty(order.Status, "ORDERED"))

	switch order.Status {
	case "ORDERED", "PARTIAL", "RECEIVED", "CANCELLED":
	default:
		return newPOError(ErrInvalidPurchaseOrderInput, fmt.Sprintf("発注状態が不正です: %s", order.Status))
	}

	if order.OrderDate == "" {
		order.OrderDate = time.Now().Format("2006-01-02")
	} else {
		parsedDate, err := utils.ParseFlexibleDate(order.OrderDate)
		if err != nil || parsedDate.IsZero() || parsedDate.Year() < 1900 {
			return newPOError(ErrInvalidPurchaseOrderInput, fmt.Sprintf("発注日時の形式が不正です: %s", order.OrderDate))
		}
		order.OrderDate = parsedDate.Format("2006-01-02")
	}

	if order.SupplierID == "" || order.EmployeeID == "" {
		return newPOError(ErrInvalidPurchaseOrderInput, "仕入先および担当従業員は必須です")
	}
	if order.ShippingFee != 0 {
		return newPOError(ErrInvalidPurchaseOrderInput, "発注ヘッダーの送料を手指定することはできません（明細送料の合計から自動計算されます）")
	}
	if len(order.Sites) == 0 {
		return newPOError(ErrInvalidPurchaseOrderInput, "明細情報が指定されていません")
	}

	totalItemsCount := 0
	var calculatedShippingFee float64
	for i := range order.Sites {
		site := &order.Sites[i]
		// 現場名・担当者IDの正規化（全角スペース・全角記号の統一）
		utils.TrimStrings(&site.SiteName, &site.AssignedEmployeeID)
		site.AssignedEmployeeID = utils.NormalizeText(site.AssignedEmployeeID)
		if site.SiteName != "" {
			site.SiteName = utils.NormalizeSymbols(site.SiteName)
		}

		totalItemsCount += len(site.Items)
		for j := range site.Items {
			item := &site.Items[j]
			utils.TrimStrings(&item.ItemID, &item.ItemNotes, &item.Maker, &item.ItemName, &item.ItemNumber, &item.Unit)
			item.ItemID = utils.NormalizeText(item.ItemID)

			if item.ItemID == "" {
				return newPOError(ErrInvalidPurchaseOrderInput, "発注明細の品目IDは必須です")
			}
			if item.Quantity <= 0 {
				return newPOError(ErrInvalidPurchaseOrderInput, "発注明細の数量は1以上で指定してください")
			}
			if item.UnitPrice <= 0 {
				return newPOError(ErrInvalidPurchaseOrderInput, "発注明細の単価が未入力です（0より大きい値を指定してください）")
			}
			if item.ShippingFee < 0 {
				return newPOError(ErrInvalidPurchaseOrderInput, "発注明細の送料は0以上で指定してください")
			}
			calculatedShippingFee += item.ShippingFee
		}
	}

	if totalItemsCount == 0 {
		return newPOError(ErrInvalidPurchaseOrderInput, "発注明細が1件も指定されていません")
	}

	order.ShippingFee = calculatedShippingFee

	tx := s.poRepo.GetDB().Begin()
	if tx.Error != nil {
		return errors.Wrap(tx.Error, "トランザクション開始エラー")
	}
	defer tx.Rollback()

	itemRepoTx := s.itemRepo
	if tc, ok := s.itemRepo.(interface{ WithTx(*gorm.DB) repository.ItemRepository }); ok {
		itemRepoTx = tc.WithTx(tx)
	}
	itemCache := make(map[string]*model.Item)
	for i := range order.Sites {
		for j := range order.Sites[i].Items {
			if err := populateItemSnapshot(itemRepoTx, itemCache, &order.Sites[i].Items[j]); err != nil {
				return err
			}
		}
	}

	if err := s.poRepo.CreateOrder(tx, order); err != nil {
		return errors.Wrapf(err, "発注作成エラー (SupplierID: %s)", order.SupplierID)
	}

	if err := tx.Commit().Error; err != nil {
		return errors.Wrapf(err, "発注作成コミットエラー (OrderID: %d)", order.OrderID)
	}
	return nil
}

// CreateBulkOrders 現場起点一括発注（仕入先ごとに3層構造の発注データに自動分割して作成）
func (s *purchaseOrderService) CreateBulkOrders(input *model.BulkCreatePurchaseOrderInput) ([]*model.PurchaseOrder, error) {
	if input == nil {
		return nil, newPOError(ErrInvalidPurchaseOrderInput, "一括発注データが指定されていません")
	}

	utils.TrimStrings(&input.EmployeeID, &input.SiteName, &input.AssignedEmployeeID, &input.Notes, &input.OrderDate)
	input.EmployeeID = utils.NormalizeText(input.EmployeeID)
	input.AssignedEmployeeID = utils.NormalizeText(input.AssignedEmployeeID)
	if input.SiteName != "" {
		input.SiteName = utils.NormalizeSymbols(input.SiteName)
	}

	if input.OrderDate == "" {
		input.OrderDate = time.Now().Format("2006-01-02")
	} else {
		parsedDate, err := utils.ParseFlexibleDate(input.OrderDate)
		if err != nil || parsedDate.IsZero() || parsedDate.Year() < 1900 {
			return nil, newPOError(ErrInvalidPurchaseOrderInput, fmt.Sprintf("発注日時の形式が不正です: %s", input.OrderDate))
		}
		input.OrderDate = parsedDate.Format("2006-01-02")
	}

	if input.EmployeeID == "" {
		return nil, newPOError(ErrInvalidPurchaseOrderInput, "発注担当者は必須です")
	}
	if len(input.Items) == 0 {
		return nil, newPOError(ErrInvalidPurchaseOrderInput, "明細が1件も指定されていません")
	}

	// 1. 明細を正規化済み SupplierID ごとに登場順を保ってグループ化
	groupedItems := make(map[string][]model.BulkCreatePurchaseItemInput)
	supplierOrder := make([]string, 0)
	for i := range input.Items {
		item := &input.Items[i]
		utils.TrimStrings(&item.SupplierID, &item.ItemID, &item.ItemNotes)
		item.SupplierID = utils.NormalizeText(item.SupplierID)
		item.ItemID = utils.NormalizeText(item.ItemID)

		if item.SupplierID == "" {
			return nil, newPOError(ErrInvalidPurchaseOrderInput, "全明細の仕入先を指定してください")
		}
		if item.ItemID == "" {
			return nil, newPOError(ErrInvalidPurchaseOrderInput, "全明細の品目IDを指定してください")
		}
		if item.Quantity <= 0 {
			return nil, newPOError(ErrInvalidPurchaseOrderInput, "発注明細の数量は1以上で指定してください")
		}
		if item.UnitPrice <= 0 {
			return nil, newPOError(ErrInvalidPurchaseOrderInput, "発注明細の単価が未入力です（0より大きい値を指定してください）")
		}
		if item.ShippingFee < 0 {
			return nil, newPOError(ErrInvalidPurchaseOrderInput, "発注明細の送料は0以上で指定してください")
		}

		if _, exists := groupedItems[item.SupplierID]; !exists {
			supplierOrder = append(supplierOrder, item.SupplierID)
		}
		groupedItems[item.SupplierID] = append(groupedItems[item.SupplierID], *item)
	}

	tx := s.poRepo.GetDB().Begin()
	if tx.Error != nil {
		return nil, errors.Wrap(tx.Error, "一括発注トランザクション開始エラー")
	}
	defer tx.Rollback()

	itemRepoTx := s.itemRepo
	if tc, ok := s.itemRepo.(interface{ WithTx(*gorm.DB) repository.ItemRepository }); ok {
		itemRepoTx = tc.WithTx(tx)
	}
	itemCache := make(map[string]*model.Item)

	var createdOrders []*model.PurchaseOrder

	// 2. 仕入先ごとに PurchaseOrder ヘッダー、Site、明細を作成
	for _, supplierID := range supplierOrder {
		items := groupedItems[supplierID]
		var totalShippingFee float64
		var poItems []model.PurchaseOrderItem

		for _, item := range items {
			totalShippingFee += item.ShippingFee
			poi := model.PurchaseOrderItem{
				ItemID:      item.ItemID,
				Quantity:    item.Quantity,
				UnitPrice:   item.UnitPrice,
				ShippingFee: item.ShippingFee,
				ItemNotes:   item.ItemNotes,
			}
			if err := populateItemSnapshot(itemRepoTx, itemCache, &poi); err != nil {
				return nil, err
			}
			poItems = append(poItems, poi)
		}

		poSite := model.PurchaseOrderSite{
			SiteName:           input.SiteName,
			AssignedEmployeeID: input.AssignedEmployeeID,
			Items:              poItems,
		}

		po := &model.PurchaseOrder{
			OrderDate:   input.OrderDate,
			SupplierID:  supplierID,
			EmployeeID:  input.EmployeeID,
			ShippingFee: totalShippingFee,
			Status:      "ORDERED",
			Notes:       input.Notes,
			Sites:       []model.PurchaseOrderSite{poSite},
		}

		if err := s.poRepo.CreateOrder(tx, po); err != nil {
			return nil, errors.Wrapf(err, "仕入先(%s)の発注作成失敗", supplierID)
		}

		createdOrders = append(createdOrders, po)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, errors.Wrap(err, "一括発注コミットエラー")
	}

	return createdOrders, nil
}

func (s *purchaseOrderService) GetOrderByID(orderID int) (*model.PurchaseOrder, error) {
	if orderID <= 0 {
		return nil, errors.New("有効な発注IDを指定してください")
	}
	order, err := s.poRepo.GetOrderByID(orderID)
	if err != nil {
		return nil, errors.Wrapf(err, "発注詳細取得エラー (OrderID: %d)", orderID)
	}
	return order, nil
}

func (s *purchaseOrderService) GetAllOrders() ([]model.PurchaseOrder, error) {
	orders, err := s.poRepo.GetAllOrders()
	if err != nil {
		return nil, errors.Wrap(err, "発注一覧取得エラー")
	}
	return orders, nil
}

func (s *purchaseOrderService) GetAllOrderSites() ([]model.PurchaseOrderSite, error) {
	sites, err := s.poRepo.GetAllOrderSites()
	if err != nil {
		return nil, errors.Wrap(err, "発注現場グループ一覧取得エラー")
	}
	return sites, nil
}

func (s *purchaseOrderService) GetAllOrderItems() ([]model.PurchaseOrderItem, error) {
	items, err := s.poRepo.GetAllOrderItems()
	if err != nil {
		return nil, errors.Wrap(err, "発注明細一覧取得エラー")
	}
	return items, nil
}

// UpsertOrderFromCSV はCSVインポート用に発注ヘッダーを登録・更新します
func (s *purchaseOrderService) UpsertOrderFromCSV(order *model.PurchaseOrder) error {
	utils.TrimStrings(&order.SupplierID, &order.EmployeeID, &order.Notes, &order.OrderDate, &order.Status)
	order.SupplierID = utils.NormalizeText(order.SupplierID)
	order.EmployeeID = utils.NormalizeText(order.EmployeeID)
	order.Status = strings.ToUpper(utils.DefaultIfEmpty(order.Status, "ORDERED"))

	if order.SupplierID == "" || order.EmployeeID == "" {
		return errors.New("仕入先および担当従業員は必須です")
	}
	if order.ShippingFee < 0 {
		return errors.New("送料は0以上で指定してください")
	}
	switch order.Status {
	case "ORDERED", "PARTIAL", "RECEIVED", "CANCELLED":
	default:
		return errors.Errorf("発注状態が不正です: %s", order.Status)
	}

	if order.OrderDate == "" {
		return errors.New("発注日時は必須です")
	}
	parsedDate, err := utils.ParseFlexibleDate(order.OrderDate)
	if err != nil || parsedDate.IsZero() || parsedDate.Year() < 1900 {
		return errors.Errorf("発注日時の形式が不正です: %s", order.OrderDate)
	}
	order.OrderDate = parsedDate.Format("2006-01-02")

	if err := s.poRepo.UpsertOrder(nil, order); err != nil {
		return errors.Wrapf(err, "CSV発注ヘッダー保存エラー (OrderID: %d)", order.OrderID)
	}
	return nil
}

// UpsertOrderSiteFromCSV はCSVインポート用に発注現場グループを登録・更新します
func (s *purchaseOrderService) UpsertOrderSiteFromCSV(site *model.PurchaseOrderSite) error {
	utils.TrimStrings(&site.SiteName, &site.AssignedEmployeeID)
	site.AssignedEmployeeID = utils.NormalizeText(site.AssignedEmployeeID)
	if site.OrderID <= 0 {
		return errors.New("有効な発注IDが必要です")
	}
	if site.SiteName != "" {
		site.SiteName = utils.NormalizeSymbols(site.SiteName)
	}
	if err := s.poRepo.UpsertOrderSite(nil, site); err != nil {
		return errors.Wrapf(err, "CSV発注現場保存エラー (OrderID: %d, OrderSiteID: %d)", site.OrderID, site.OrderSiteID)
	}
	return nil
}

// UpsertOrderItemFromCSV はCSVインポート用に発注明細を登録・更新します
func (s *purchaseOrderService) UpsertOrderItemFromCSV(item *model.PurchaseOrderItem) error {
	utils.TrimStrings(&item.ItemID, &item.ItemNotes, &item.Maker, &item.ItemName, &item.ItemNumber, &item.Unit)
	item.ItemID = utils.NormalizeText(item.ItemID)
	if item.Maker != "" {
		item.Maker = utils.NormalizeSymbols(item.Maker)
	}
	if item.ItemName != "" {
		item.ItemName = utils.NormalizeItemName(item.ItemName)
	}
	if item.ItemNumber != "" {
		item.ItemNumber = utils.NormalizeText(item.ItemNumber)
	}
	if item.OrderID <= 0 || item.ItemID == "" {
		return errors.New("発注IDおよび品目IDは必須です")
	}
	if item.Quantity <= 0 {
		return errors.New("数量は1以上で指定してください")
	}
	if item.UnitPrice < 0 || item.ShippingFee < 0 {
		return errors.New("単価・送料は0以上で指定してください")
	}
	if err := s.poRepo.UpsertOrderItem(nil, item); err != nil {
		return errors.Wrapf(err, "CSV発注明細保存エラー (OrderID: %d, OrderItemID: %d)", item.OrderID, item.OrderItemID)
	}
	return nil
}

// ReceiveOrderItem 入荷登録処理（明細入荷処理 ＋ 発注ステータス更新）
func (s *purchaseOrderService) ReceiveOrderItem(orderID, orderItemID int, warehouseID, employeeID string) error {
	if orderID <= 0 || orderItemID <= 0 {
		return newPOError(ErrInvalidPurchaseOrderInput, "有効な発注IDおよび明細IDを指定してください")
	}

	// トランザクション内で参照と更新を一貫して行う
	tx := s.poRepo.GetDB().Begin()
	if tx.Error != nil {
		return errors.Wrapf(tx.Error, "入荷処理トランザクション開始エラー (OrderID: %d)", orderID)
	}
	defer tx.Rollback()

	txRepo := s.poRepo
	if tc, ok := s.poRepo.(interface{ WithTx(*gorm.DB) repository.PurchaseOrderRepository }); ok {
		txRepo = tc.WithTx(tx)
	}

	order, err := txRepo.GetOrderByID(orderID)
	if err != nil {
		return errors.Wrapf(err, "発注情報の取得に失敗しました (OrderID: %d)", orderID)
	}
	if order == nil {
		return newPOError(ErrPurchaseOrderNotFound, fmt.Sprintf("対象の発注情報が見つかりません (ID: %d)", orderID))
	}
	if strings.EqualFold(order.Status, "CANCELLED") {
		return newPOError(ErrPurchaseOrderConflict, "キャンセル済みの発注は入荷処理できません")
	}

	// 対象明細の抽出および他明細の入荷状態確認
	var targetItem *model.PurchaseOrderItem
	allReceived := true

	for i := range order.Sites {
		for j := range order.Sites[i].Items {
			item := &order.Sites[i].Items[j]
			if item.OrderItemID == orderItemID {
				targetItem = item
			} else if item.ReceivedAt == nil {
				allReceived = false
			}
		}
	}

	if targetItem == nil {
		return newPOError(ErrPurchaseOrderNotFound, fmt.Sprintf("指定された明細IDが見つかりません (OrderItemID: %d)", orderItemID))
	}

	if targetItem.ReceivedAt != nil {
		return newPOError(ErrPurchaseOrderConflict, "指定された明細はすでに入荷処理済みです")
	}

	now := time.Now()

	// (A) 明細の入荷日時を更新
	if err := txRepo.UpdateOrderItemReceived(tx, orderItemID, now); err != nil {
		return errors.Wrapf(err, "明細入荷状態更新エラー (OrderID: %d, OrderItemID: %d)", orderID, orderItemID)
	}

	// (B) 在庫マスター＆履歴の更新（StockRepository の既存ロジックを呼出）
	// stockTx := &model.StockTransaction{
	// ItemID:          targetItem.ItemID,
	// 	WarehouseID:     warehouseID,
	// 	TransactionType: "入庫",
	// 	Quantity:        targetItem.Quantity,
	// 	ActualUnitPrice: targetItem.UnitPrice,
	// 	EmployeeID:      employeeID,
	// }

	// if err := s.stockRepo.ProcessTransaction(tx, stockTx); err != nil {
	// 	return fmt.Errorf("自動入庫処理エラー: %w", err)
	// }

	// (C) 全明細の入荷状態を判定して、発注ヘッダーのステータスを更新
	newStatus := "PARTIAL"
	if allReceived {
		newStatus = "RECEIVED"
	}

	if err := txRepo.UpdateOrderStatus(tx, orderID, newStatus); err != nil {
		return errors.Wrapf(err, "発注ステータス更新エラー (OrderID: %d, Status: %s)", orderID, newStatus)
	}

	if err := tx.Commit().Error; err != nil {
		return errors.Wrapf(err, "入荷処理コミットエラー (OrderID: %d, OrderItemID: %d)", orderID, orderItemID)
	}
	return nil
}

// populateItemSnapshot は品目マスタから発注明細のスナップショット項目を補完します
func populateItemSnapshot(itemRepo repository.ItemRepository, cache map[string]*model.Item, item *model.PurchaseOrderItem) error {
	if itemRepo == nil || item == nil || item.ItemID == "" {
		return nil
	}

	masterItem, ok := cache[item.ItemID]
	if !ok {
		fetched, err := itemRepo.GetItemByID(item.ItemID)
		if err != nil {
			return errors.Wrapf(err, "品目マスタ取得エラー (ItemID: %s)", item.ItemID)
		}
		if fetched == nil {
			return newPOError(ErrInvalidPurchaseOrderInput, fmt.Sprintf("指定された品目が見つかりません (品目ID: %s)", item.ItemID))
		}
		masterItem = fetched
		cache[item.ItemID] = masterItem
	}

	item.Maker = utils.DefaultIfEmpty(item.Maker, masterItem.Maker)
	item.ItemName = utils.DefaultIfEmpty(item.ItemName, masterItem.ItemName)
	item.ItemNumber = utils.DefaultIfEmpty(item.ItemNumber, masterItem.ItemNumber)
	item.Unit = utils.DefaultIfEmpty(item.Unit, masterItem.Unit)
	return nil
}

// CreateIntegratedOrder は新規仕入先・新規メーカー・新規品目の登録と仕入先起点発注を1トランザクションで実行します
func (s *purchaseOrderService) CreateIntegratedOrder(input *model.IntegratedCreatePurchaseOrderInput) (*model.PurchaseOrder, error) {
	if input == nil {
		return nil, newPOError(ErrInvalidPurchaseOrderInput, "発注データが指定されていません")
	}
	if s.supplierService == nil || s.makerService == nil || s.itemService == nil {
		return nil, errors.New("統合登録用のマスタサービスが初期化されていません")
	}

	utils.TrimStrings(&input.OrderDate, &input.SupplierID, &input.NewSupplierName, &input.EmployeeID, &input.Notes)
	input.SupplierID = utils.NormalizeText(input.SupplierID)
	input.EmployeeID = utils.NormalizeText(input.EmployeeID)

	normalizedDate, err := normalizeAndValidateOrderDate(input.OrderDate)
	if err != nil {
		return nil, err
	}
	if input.EmployeeID == "" {
		return nil, newPOError(ErrInvalidPurchaseOrderInput, "担当従業員は必須です")
	}
	if input.SupplierID == "" || input.SupplierID == "__NEW__" {
		if strings.TrimSpace(input.NewSupplierName) == "" {
			return nil, newPOError(ErrInvalidPurchaseOrderInput, "仕入先または新規仕入先名を指定してください")
		}
	}
	if len(input.Sites) == 0 {
		return nil, newPOError(ErrInvalidPurchaseOrderInput, "明細情報が指定されていません")
	}

	totalItems := 0
	for i := range input.Sites {
		site := &input.Sites[i]
		utils.TrimStrings(&site.SiteName, &site.AssignedEmployeeID)
		site.AssignedEmployeeID = utils.NormalizeText(site.AssignedEmployeeID)
		if site.SiteName != "" {
			site.SiteName = utils.NormalizeSymbols(site.SiteName)
		}
		for j := range site.Items {
			if err := validateIntegratedItem(&site.Items[j], false); err != nil {
				return nil, err
			}
			totalItems++
		}
	}
	if totalItems == 0 {
		return nil, newPOError(ErrInvalidPurchaseOrderInput, "発注明細が1件も指定されていません")
	}

	tx := s.poRepo.GetDB().Begin()
	if tx.Error != nil {
		return nil, errors.Wrap(tx.Error, "統合発注トランザクション開始エラー")
	}
	defer tx.Rollback()

	txSvc := s.WithTx(tx).(*purchaseOrderService)

	resolvedSupplierID, err := txSvc.resolveSupplierInTx(input.SupplierID, input.NewSupplierName)
	if err != nil {
		return nil, err
	}

	itemCache := make(map[string]*model.Item)
	poSites := make([]model.PurchaseOrderSite, 0, len(input.Sites))
	var totalShippingFee float64

	for _, site := range input.Sites {
		if len(site.Items) == 0 {
			continue
		}
		poItems := make([]model.PurchaseOrderItem, 0, len(site.Items))
		for _, item := range site.Items {
			poi, err := txSvc.resolveIntegratedItemInTx(itemCache, item)
			if err != nil {
				return nil, err
			}
			totalShippingFee += poi.ShippingFee
			poItems = append(poItems, poi)
		}
		poSites = append(poSites, model.PurchaseOrderSite{
			SiteName:           site.SiteName,
			AssignedEmployeeID: site.AssignedEmployeeID,
			Items:              poItems,
		})
	}

	po := &model.PurchaseOrder{
		OrderDate:   normalizedDate,
		SupplierID:  resolvedSupplierID,
		EmployeeID:  input.EmployeeID,
		ShippingFee: totalShippingFee,
		Status:      "ORDERED",
		Notes:       input.Notes,
		Sites:       poSites,
	}

	if err := txSvc.poRepo.CreateOrder(tx, po); err != nil {
		return nil, errors.Wrapf(err, "統合発注作成エラー (SupplierID: %s)", resolvedSupplierID)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, errors.Wrapf(err, "統合発注コミットエラー (OrderID: %d)", po.OrderID)
	}
	createdOrder, err := s.poRepo.GetOrderByID(po.OrderID)
	if err != nil {
		return nil, errors.Wrapf(err, "統合発注再取得エラー (OrderID: %d)", po.OrderID)
	}
	return createdOrder, nil
}

// CreateIntegratedBulkOrders は新規仕入先・新規メーカー・新規品目の登録と現場起点一括発注を1トランザクションで実行します
func (s *purchaseOrderService) CreateIntegratedBulkOrders(input *model.IntegratedBulkCreatePurchaseOrderInput) ([]*model.PurchaseOrder, error) {
	if input == nil {
		return nil, newPOError(ErrInvalidPurchaseOrderInput, "一括発注データが指定されていません")
	}
	if s.supplierService == nil || s.makerService == nil || s.itemService == nil {
		return nil, errors.New("統合登録用のマスタサービスが初期化されていません")
	}

	utils.TrimStrings(&input.OrderDate, &input.EmployeeID, &input.SiteName, &input.AssignedEmployeeID, &input.Notes)
	input.EmployeeID = utils.NormalizeText(input.EmployeeID)
	input.AssignedEmployeeID = utils.NormalizeText(input.AssignedEmployeeID)
	if input.SiteName != "" {
		input.SiteName = utils.NormalizeSymbols(input.SiteName)
	}

	normalizedDate, err := normalizeAndValidateOrderDate(input.OrderDate)
	if err != nil {
		return nil, err
	}
	if input.EmployeeID == "" {
		return nil, newPOError(ErrInvalidPurchaseOrderInput, "発注担当者は必須です")
	}
	if len(input.Items) == 0 {
		return nil, newPOError(ErrInvalidPurchaseOrderInput, "明細が1件も指定されていません")
	}

	for i := range input.Items {
		if err := validateIntegratedItem(&input.Items[i], true); err != nil {
			return nil, err
		}
	}

	tx := s.poRepo.GetDB().Begin()
	if tx.Error != nil {
		return nil, errors.Wrap(tx.Error, "統合一括発注トランザクション開始エラー")
	}
	defer tx.Rollback()

	txSvc := s.WithTx(tx).(*purchaseOrderService)
	itemCache := make(map[string]*model.Item)

	groupedItems := make(map[string][]model.PurchaseOrderItem)
	supplierOrder := make([]string, 0)

	for _, item := range input.Items {
		resolvedSupplierID, err := txSvc.resolveSupplierInTx(item.SupplierID, item.NewSupplierName)
		if err != nil {
			return nil, err
		}
		poi, err := txSvc.resolveIntegratedItemInTx(itemCache, item)
		if err != nil {
			return nil, err
		}
		if _, exists := groupedItems[resolvedSupplierID]; !exists {
			supplierOrder = append(supplierOrder, resolvedSupplierID)
		}
		groupedItems[resolvedSupplierID] = append(groupedItems[resolvedSupplierID], poi)
	}

	createdIDs := make([]int, 0, len(supplierOrder))
	for _, supplierID := range supplierOrder {
		items := groupedItems[supplierID]
		var totalShippingFee float64
		for _, it := range items {
			totalShippingFee += it.ShippingFee
		}

		po := &model.PurchaseOrder{
			OrderDate:   normalizedDate,
			SupplierID:  supplierID,
			EmployeeID:  input.EmployeeID,
			ShippingFee: totalShippingFee,
			Status:      "ORDERED",
			Notes:       input.Notes,
			Sites: []model.PurchaseOrderSite{
				{
					SiteName:           input.SiteName,
					AssignedEmployeeID: input.AssignedEmployeeID,
					Items:              items,
				},
			},
		}
		if err := txSvc.poRepo.CreateOrder(tx, po); err != nil {
			return nil, errors.Wrapf(err, "仕入先(%s)の発注作成失敗", supplierID)
		}
		createdIDs = append(createdIDs, po.OrderID)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, errors.Wrap(err, "統合一括発注コミットエラー")
	}

	results := make([]*model.PurchaseOrder, 0, len(createdIDs))
	for _, id := range createdIDs {
		fetched, err := s.poRepo.GetOrderByID(id)
		if err != nil {
			return nil, errors.Wrapf(err, "統合一括発注再取得エラー (OrderID: %d)", id)
		}
		if fetched != nil {
			results = append(results, fetched)
		}
	}
	return results, nil
}

// UpdateOrder は既存発注のヘッダー（発注日・備考）・現場・未入荷明細を1トランザクションで更新します
func (s *purchaseOrderService) UpdateOrder(orderID int, input *model.PurchaseOrder) (*model.PurchaseOrder, error) {
	if orderID <= 0 || input == nil {
		return nil, newPOError(ErrInvalidPurchaseOrderInput, "有効な発注IDおよび更新内容を指定してください")
	}

	utils.TrimStrings(&input.OrderDate, &input.Notes)
	normalizedDate, err := normalizeAndValidateOrderDate(input.OrderDate)
	if err != nil {
		return nil, err
	}
	input.OrderDate = normalizedDate

	if input.ShippingFee != 0 {
		return nil, newPOError(ErrInvalidPurchaseOrderInput, "発注ヘッダーの送料を手指定することはできません（明細送料の合計から自動計算されます）")
	}

	totalItems := 0
	for i := range input.Sites {
		site := &input.Sites[i]
		utils.TrimStrings(&site.SiteName, &site.AssignedEmployeeID)
		site.AssignedEmployeeID = utils.NormalizeText(site.AssignedEmployeeID)
		if site.SiteName != "" {
			site.SiteName = utils.NormalizeSymbols(site.SiteName)
		}
		for j := range site.Items {
			item := &site.Items[j]
			utils.TrimStrings(&item.ItemID, &item.ItemNotes, &item.Maker, &item.ItemName, &item.ItemNumber, &item.Unit)
			item.ItemID = utils.NormalizeText(item.ItemID)
			if item.ItemID == "" {
				return nil, newPOError(ErrInvalidPurchaseOrderInput, "発注明細の品目IDは必須です")
			}
			if item.Quantity <= 0 {
				return nil, newPOError(ErrInvalidPurchaseOrderInput, "発注明細の数量は1以上で指定してください")
			}
			if item.UnitPrice <= 0 {
				return nil, newPOError(ErrInvalidPurchaseOrderInput, "発注明細の単価が未入力です（0より大きい値を指定してください）")
			}
			if item.ShippingFee < 0 {
				return nil, newPOError(ErrInvalidPurchaseOrderInput, "発注明細の送料は0以上で指定してください")
			}
			totalItems++
		}
	}
	if totalItems == 0 {
		return nil, newPOError(ErrInvalidPurchaseOrderInput, "発注明細は1件以上指定してください")
	}

	tx := s.poRepo.GetDB().Begin()
	if tx.Error != nil {
		return nil, errors.Wrapf(tx.Error, "発注更新トランザクション開始エラー (OrderID: %d)", orderID)
	}
	defer tx.Rollback()

	txSvc := s.WithTx(tx).(*purchaseOrderService)
	existing, err := txSvc.poRepo.GetOrderByID(orderID)
	if err != nil {
		return nil, errors.Wrapf(err, "発注情報取得エラー (OrderID: %d)", orderID)
	}
	if existing == nil {
		return nil, newPOError(ErrPurchaseOrderNotFound, fmt.Sprintf("対象の発注情報が見つかりません (ID: %d)", orderID))
	}
	if strings.EqualFold(existing.Status, "CANCELLED") {
		return nil, newPOError(ErrPurchaseOrderConflict, "キャンセル済みの発注は編集できません")
	}
	if strings.EqualFold(existing.Status, "RECEIVED") {
		return nil, newPOError(ErrPurchaseOrderConflict, "入荷完了済みの発注は編集できません")
	}

	// 入荷済み明細の削除・条件変更を事前に拒否
	existingItemMap := make(map[int]model.PurchaseOrderItem)
	for _, sItem := range existing.Sites {
		for _, it := range sItem.Items {
			existingItemMap[it.OrderItemID] = it
		}
	}
	submittedIDs := make(map[int]bool)
	itemCache := make(map[string]*model.Item)

	for i := range input.Sites {
		for j := range input.Sites[i].Items {
			it := &input.Sites[i].Items[j]
			if it.OrderItemID > 0 {
				prev, ok := existingItemMap[it.OrderItemID]
				if !ok {
					return nil, newPOError(ErrInvalidPurchaseOrderInput, fmt.Sprintf("指定された明細IDが対象の発注に存在しません (OrderItemID: %d)", it.OrderItemID))
				}
				submittedIDs[it.OrderItemID] = true
				if prev.ReceivedAt != nil {
					if prev.ItemID != it.ItemID || prev.Quantity != it.Quantity || prev.UnitPrice != it.UnitPrice || prev.ShippingFee != it.ShippingFee {
						return nil, newPOError(ErrPurchaseOrderConflict, fmt.Sprintf("入荷済みの明細は数量・単価・送料・品目を変更できません (OrderItemID: %d)", it.OrderItemID))
					}
					continue
				}
			}
			if err := populateItemSnapshot(txSvc.itemRepo, itemCache, it); err != nil {
				return nil, err
			}
		}
	}
	for id, prev := range existingItemMap {
		if !submittedIDs[id] && prev.ReceivedAt != nil {
			return nil, newPOError(ErrPurchaseOrderConflict, fmt.Sprintf("入荷済みの明細は削除できません (OrderItemID: %d)", id))
		}
	}

	if err := txSvc.poRepo.UpdateOrder(tx, existing, input); err != nil {
		return nil, errors.Wrapf(err, "発注更新エラー (OrderID: %d)", orderID)
	}
	if err := tx.Commit().Error; err != nil {
		return nil, errors.Wrapf(err, "発注更新コミットエラー (OrderID: %d)", orderID)
	}
	updatedOrder, err := s.poRepo.GetOrderByID(orderID)
	if err != nil {
		return nil, errors.Wrapf(err, "更新後の発注情報再取得エラー (OrderID: %d)", orderID)
	}
	return updatedOrder, nil
}

// CancelOrder は未入荷の発注をキャンセル状態（CANCELLED）に更新します
func (s *purchaseOrderService) CancelOrder(orderID int) error {
	if orderID <= 0 {
		return newPOError(ErrInvalidPurchaseOrderInput, "有効な発注IDを指定してください")
	}

	tx := s.poRepo.GetDB().Begin()
	if tx.Error != nil {
		return errors.Wrapf(tx.Error, "発注キャンセルトランザクション開始エラー (OrderID: %d)", orderID)
	}
	defer tx.Rollback()

	txSvc := s.WithTx(tx).(*purchaseOrderService)
	existing, err := txSvc.poRepo.GetOrderByID(orderID)
	if err != nil {
		return errors.Wrapf(err, "発注情報取得エラー (OrderID: %d)", orderID)
	}
	if existing == nil {
		return newPOError(ErrPurchaseOrderNotFound, fmt.Sprintf("対象の発注情報が見つかりません (ID: %d)", orderID))
	}
	if strings.EqualFold(existing.Status, "CANCELLED") {
		return newPOError(ErrPurchaseOrderConflict, "この発注はすでにキャンセル済みです")
	}
	if strings.EqualFold(existing.Status, "RECEIVED") || strings.EqualFold(existing.Status, "PARTIAL") {
		return newPOError(ErrPurchaseOrderConflict, "入荷済みの明細を含む発注はキャンセルできません")
	}
	for _, site := range existing.Sites {
		for _, item := range site.Items {
			if item.ReceivedAt != nil {
				return newPOError(ErrPurchaseOrderConflict, "入荷済みの明細を含む発注はキャンセルできません")
			}
		}
	}

	if err := txSvc.poRepo.UpdateOrderStatus(tx, orderID, "CANCELLED"); err != nil {
		return errors.Wrapf(err, "発注キャンセル更新エラー (OrderID: %d)", orderID)
	}
	if err := tx.Commit().Error; err != nil {
		return errors.Wrapf(err, "発注キャンセルコミットエラー (OrderID: %d)", orderID)
	}
	return nil
}

func normalizeAndValidateOrderDate(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Now().Format("2006-01-02"), nil
	}
	parsedDate, err := utils.ParseFlexibleDate(trimmed)
	if err != nil || parsedDate.IsZero() || parsedDate.Year() < 1900 {
		return "", newPOError(ErrInvalidPurchaseOrderInput, fmt.Sprintf("発注日時の形式が不正です: %s", raw))
	}
	return parsedDate.Format("2006-01-02"), nil
}

func validateIntegratedItem(item *model.IntegratedOrderItemInput, requireSupplier bool) error {
	utils.TrimStrings(&item.SupplierID, &item.NewSupplierName, &item.ItemID, &item.ItemNotes)
	item.SupplierID = utils.NormalizeText(item.SupplierID)
	item.ItemID = utils.NormalizeText(item.ItemID)

	if requireSupplier {
		if item.SupplierID == "" || item.SupplierID == "__NEW__" {
			if strings.TrimSpace(item.NewSupplierName) == "" {
				return newPOError(ErrInvalidPurchaseOrderInput, "全明細の仕入先を指定してください")
			}
		}
	}

	if item.NewItem != nil {
		utils.TrimStrings(&item.NewItem.Maker, &item.NewItem.ItemName, &item.NewItem.ItemNumber, &item.NewItem.Unit)
		if item.NewItem.Maker == "" {
			return newPOError(ErrInvalidPurchaseOrderInput, "新規品目のメーカー名は必須です")
		}
		if item.NewItem.ItemName == "" {
			return newPOError(ErrInvalidPurchaseOrderInput, "新規品目の品名は必須です")
		}
		if item.NewItem.ItemNumber == "" {
			return newPOError(ErrInvalidPurchaseOrderInput, "新規品目の型式/品番は必須です")
		}
	} else if item.ItemID == "" || item.ItemID == "__NEW__" {
		return newPOError(ErrInvalidPurchaseOrderInput, "発注明細の品目IDは必須です")
	}

	if item.Quantity <= 0 {
		return newPOError(ErrInvalidPurchaseOrderInput, "発注明細の数量は1以上で指定してください")
	}
	if item.UnitPrice <= 0 {
		return newPOError(ErrInvalidPurchaseOrderInput, "発注明細の単価が未入力です（0より大きい値を指定してください）")
	}
	if item.ShippingFee < 0 {
		return newPOError(ErrInvalidPurchaseOrderInput, "発注明細の送料は0以上で指定してください")
	}
	return nil
}

func (s *purchaseOrderService) resolveSupplierInTx(supplierID, newSupplierName string) (string, error) {
	if supplierID != "" && supplierID != "__NEW__" {
		return supplierID, nil
	}
	cleaned := utils.NormalizeSymbols(newSupplierName)
	if cleaned == "" {
		return "", newPOError(ErrInvalidPurchaseOrderInput, "新しい仕入先名を入力してください")
	}

	suppliers, err := s.supplierService.GetAllSuppliers()
	if err != nil {
		return "", errors.Wrap(err, "仕入先確認エラー")
	}
	targetNorm := utils.NormalizeCompanyName(cleaned)
	if targetNorm != "" {
		for _, sup := range suppliers {
			if utils.NormalizeCompanyName(sup.SupplierName) == targetNorm {
				return sup.SupplierID, nil
			}
		}
	}

	nextID, err := s.supplierService.GenerateNextSupplierID()
	if err != nil {
		return "", errors.Wrap(err, "仕入先ID採番エラー")
	}
	newSup := model.Supplier{
		SupplierID:   nextID,
		SupplierName: cleaned,
	}
	if err := s.supplierService.UpsertSupplier(&newSup); err != nil {
		return "", newPOError(ErrInvalidPurchaseOrderInput, fmt.Sprintf("新規仕入先登録エラー: %v", err))
	}
	return newSup.SupplierID, nil
}

func (s *purchaseOrderService) resolveIntegratedItemInTx(itemCache map[string]*model.Item, input model.IntegratedOrderItemInput) (model.PurchaseOrderItem, error) {
	if input.NewItem != nil {
		resolvedMaker := input.NewItem.Maker
		if input.NewItem.IsNewMaker {
			mName, err := s.makerService.ValidateAndGetMakerName(input.NewItem.Maker)
			if err != nil {
				return model.PurchaseOrderItem{}, newPOError(ErrInvalidPurchaseOrderInput, fmt.Sprintf("新規メーカー登録エラー: %v", err))
			}
			resolvedMaker = mName
		}

		newItem := &model.Item{
			Maker:      resolvedMaker,
			ItemName:   input.NewItem.ItemName,
			ItemNumber: input.NewItem.ItemNumber,
			ItemType:   "PARTS",
			Unit:       utils.DefaultIfEmpty(input.NewItem.Unit, "個"),
		}
		if err := s.itemService.UpsertItem(newItem); err != nil {
			return model.PurchaseOrderItem{}, newPOError(ErrInvalidPurchaseOrderInput, fmt.Sprintf("新規品目登録エラー: %v", err))
		}
		itemCache[newItem.ItemID] = newItem

		return model.PurchaseOrderItem{
			ItemID:      newItem.ItemID,
			Quantity:    input.Quantity,
			UnitPrice:   input.UnitPrice,
			ShippingFee: input.ShippingFee,
			ItemNotes:   input.ItemNotes,
			Maker:       newItem.Maker,
			ItemName:    newItem.ItemName,
			ItemNumber:  newItem.ItemNumber,
			Unit:        newItem.Unit,
		}, nil
	}

	poi := model.PurchaseOrderItem{
		ItemID:      input.ItemID,
		Quantity:    input.Quantity,
		UnitPrice:   input.UnitPrice,
		ShippingFee: input.ShippingFee,
		ItemNotes:   input.ItemNotes,
	}
	if err := populateItemSnapshot(s.itemRepo, itemCache, &poi); err != nil {
		return model.PurchaseOrderItem{}, err
	}
	return poi, nil
}
