package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/utils"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PurchaseOrderService interface {
	CreateOrder(order *model.PurchaseOrder) error
	CreateBulkOrders(input *model.BulkCreatePurchaseOrderInput) ([]*model.PurchaseOrder, error)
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
	poRepo   repository.PurchaseOrderRepository
	itemRepo repository.ItemRepository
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
	return &purchaseOrderService{
		poRepo:   poRepo,
		itemRepo: itemRepo,
	}
}

// CreateOrder 単一の発注登録処理（三層構造対応）
func (s *purchaseOrderService) CreateOrder(order *model.PurchaseOrder) error {
	// ID・備考・ステータスのトリミングとデフォルト補完
	utils.TrimStrings(&order.SupplierID, &order.EmployeeID, &order.Notes, &order.OrderDate)
	order.Status = utils.DefaultIfEmpty(order.Status, "ORDERED")

	if order.SupplierID == "" || order.EmployeeID == "" {
		return fmt.Errorf("仕入先および担当従業員は必須です")
	}
	if len(order.Sites) == 0 {
		return fmt.Errorf("明細情報が指定されていません")
	}

	totalItemsCount := 0
	var calculatedShippingFee float64
	for i := range order.Sites {
		site := &order.Sites[i]
		// 現場名・担当者IDの正規化（全角スペース・全角記号の統一）
		utils.TrimStrings(&site.SiteName, &site.AssignedEmployeeID)
		if site.SiteName != "" {
			site.SiteName = utils.NormalizeSymbols(site.SiteName)
		}

		totalItemsCount += len(site.Items)
		for j := range site.Items {
			item := &site.Items[j]
			utils.TrimStrings(&item.ItemID, &item.ItemNotes)
			calculatedShippingFee += item.ShippingFee

			// 新規品目として品名・型式が送信された場合（ItemIDが空、または明示的に重複検証したいケース）
			if item.ItemID == "" {
				if err := s.validateDuplicateItem(item.ItemName, item.ItemNumber); err != nil {
					return err
				}
			}
		}
	}

	if totalItemsCount == 0 {
		return fmt.Errorf("発注明細が1件も指定されていません")
	}

	if order.ShippingFee == 0 {
		order.ShippingFee = calculatedShippingFee
	}

	tx := s.poRepo.GetDB().Begin()
	if tx.Error != nil {
		return fmt.Errorf("トランザクション開始エラー: %w", tx.Error)
	}
	defer tx.Rollback()

	if err := s.poRepo.CreateOrder(tx, order); err != nil {
		return err
	}

	return tx.Commit().Error
}

// CreateBulkOrders 現場起点一括発注（仕入先ごとに3層構造の発注データに自動分割して作成）
func (s *purchaseOrderService) CreateBulkOrders(input *model.BulkCreatePurchaseOrderInput) ([]*model.PurchaseOrder, error) {
	utils.TrimStrings(&input.EmployeeID, &input.SiteName, &input.AssignedEmployeeID, &input.Notes, &input.OrderDate)
	if input.SiteName != "" {
		input.SiteName = utils.NormalizeSymbols(input.SiteName)
	}

	if input.EmployeeID == "" {
		return nil, fmt.Errorf("発注担当者は必須です")
	}
	if len(input.Items) == 0 {
		return nil, fmt.Errorf("明細が1件も指定されていません")
	}

	// 1. 明細を SupplierID ごとにグループ化
	groupedItems := make(map[string][]model.BulkCreatePurchaseItemInput)
	for i := range input.Items {
		item := &input.Items[i]
		utils.TrimStrings(&item.SupplierID, &item.ItemID, &item.ItemNotes)
		if item.SupplierID == "" {
			return nil, fmt.Errorf("全明細の仕入先を指定してください")
		}
		groupedItems[item.SupplierID] = append(groupedItems[item.SupplierID], *item)
	}

	tx := s.poRepo.GetDB().Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("トランザクション開始エラー: %w", tx.Error)
	}
	defer tx.Rollback()

	var createdOrders []*model.PurchaseOrder

	// 2. 仕入先ごとに PurchaseOrder ヘッダー、Site、明細を作成
	for supplierID, items := range groupedItems {
		var totalShippingFee float64
		var poItems []model.PurchaseOrderItem

		for _, item := range items {
			totalShippingFee += item.ShippingFee
			poItems = append(poItems, model.PurchaseOrderItem{
				ItemID:      item.ItemID,
				Quantity:    item.Quantity,
				UnitPrice:   item.UnitPrice,
				ShippingFee: item.ShippingFee,
				ItemNotes:   item.ItemNotes,
			})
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
			return nil, fmt.Errorf("仕入先(%s)の発注作成失敗: %w", supplierID, err)
		}

		createdOrders = append(createdOrders, po)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("コミットエラー: %w", err)
	}

	return createdOrders, nil
}

func (s *purchaseOrderService) GetOrderByID(orderID int) (*model.PurchaseOrder, error) {
	if orderID <= 0 {
		return nil, fmt.Errorf("有効な発注IDを指定してください")
	}
	return s.poRepo.GetOrderByID(orderID)
}

func (s *purchaseOrderService) GetAllOrders() ([]model.PurchaseOrder, error) {
	return s.poRepo.GetAllOrders()
}

func (s *purchaseOrderService) GetAllOrderSites() ([]model.PurchaseOrderSite, error) {
	return s.poRepo.GetAllOrderSites()
}

func (s *purchaseOrderService) GetAllOrderItems() ([]model.PurchaseOrderItem, error) {
	return s.poRepo.GetAllOrderItems()
}

// UpsertOrderFromCSV はCSVインポート用に発注ヘッダーを登録・更新します
func (s *purchaseOrderService) UpsertOrderFromCSV(order *model.PurchaseOrder) error {
	utils.TrimStrings(&order.SupplierID, &order.EmployeeID, &order.Notes, &order.OrderDate, &order.Status)
	order.SupplierID = utils.NormalizeText(order.SupplierID)
	order.EmployeeID = utils.NormalizeText(order.EmployeeID)
	order.Status = strings.ToUpper(utils.DefaultIfEmpty(order.Status, "ORDERED"))

	if order.SupplierID == "" || order.EmployeeID == "" {
		return fmt.Errorf("仕入先および担当従業員は必須です")
	}
	if order.ShippingFee < 0 {
		return fmt.Errorf("送料は0以上で指定してください")
	}
	switch order.Status {
	case "ORDERED", "PARTIAL", "RECEIVED", "CANCELLED":
	default:
		return fmt.Errorf("発注状態が不正です: %s", order.Status)
	}

	if order.OrderDate == "" {
		return fmt.Errorf("発注日時は必須です")
	}
	parsedDate, err := utils.ParseFlexibleDate(order.OrderDate)
	if err != nil || parsedDate.IsZero() || parsedDate.Year() < 1900 {
		return fmt.Errorf("発注日時の形式が不正です: %s", order.OrderDate)
	}
	order.OrderDate = parsedDate.Format("2006-01-02")

	return s.poRepo.UpsertOrder(nil, order)
}

// UpsertOrderSiteFromCSV はCSVインポート用に発注現場グループを登録・更新します
func (s *purchaseOrderService) UpsertOrderSiteFromCSV(site *model.PurchaseOrderSite) error {
	utils.TrimStrings(&site.SiteName, &site.AssignedEmployeeID)
	site.AssignedEmployeeID = utils.NormalizeText(site.AssignedEmployeeID)
	if site.OrderID <= 0 {
		return fmt.Errorf("有効な発注IDが必要です")
	}
	if site.SiteName != "" {
		site.SiteName = utils.NormalizeSymbols(site.SiteName)
	}
	return s.poRepo.UpsertOrderSite(nil, site)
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
		return fmt.Errorf("発注IDおよび品目IDは必須です")
	}
	if item.Quantity <= 0 {
		return fmt.Errorf("数量は1以上で指定してください")
	}
	if item.UnitPrice < 0 || item.ShippingFee < 0 {
		return fmt.Errorf("単価・送料は0以上で指定してください")
	}
	return s.poRepo.UpsertOrderItem(nil, item)
}

// ReceiveOrderItem 入荷登録処理（明細入荷処理 ＋ 発注ステータス更新）
func (s *purchaseOrderService) ReceiveOrderItem(orderID, orderItemID int, warehouseID, employeeID string) error {
	order, err := s.poRepo.GetOrderByID(orderID)
	if err != nil || order == nil {
		return fmt.Errorf("対象の発注情報が見つかりません (ID: %d)", orderID)
	}

	// 対象明細の抽出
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
		return fmt.Errorf("指定された明細IDが見つかりません (OrderItemID: %d)", orderItemID)
	}

	if targetItem.ReceivedAt != nil {
		return fmt.Errorf("指定された明細はすでに入荷処理済みです")
	}

	now := time.Now()

	// 2. トランザクション制御
	tx := s.poRepo.GetDB().Begin()
	if tx.Error != nil {
		return fmt.Errorf("トランザクション開始エラー: %w", tx.Error)
	}
	defer tx.Rollback()

	// (A) 明細の入荷日時を更新
	if err := s.poRepo.UpdateOrderItemReceived(tx, orderItemID, now); err != nil {
		return fmt.Errorf("明細入荷状態更新エラー: %w", err)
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
	// allReceived := true
	// for _, item := range order.Items {
	// 	if item.OrderItemID == orderItemID {
	// 		continue // 今回入荷した明細
	// 	}
	// 	if item.ReceivedAt == nil {
	// 		allReceived = false
	// 		break
	// 	}
	// }

	newStatus := "PARTIAL"
	if allReceived {
		newStatus = "RECEIVED"
	}

	if err := s.poRepo.UpdateOrderStatus(tx, orderID, newStatus); err != nil {
		return fmt.Errorf("発注ステータス更新エラー: %w", err)
	}

	return tx.Commit().Error
}

// validateDuplicateItem は指定された品名・型式の組み合わせが既存品目マスタに存在するか検証します
func (s *purchaseOrderService) validateDuplicateItem(itemName, itemNumber string) error {
	if s.itemRepo == nil {
		return nil
	}

	normName := utils.NormalizeItemName(itemName)
	normNumber := utils.NormalizeText(itemNumber)

	// 品名が空の場合は品目重複チェックの対象外（必須チェックは別箇所で実施）
	if normName == "" {
		return nil
	}

	existingList, err := s.itemRepo.GetAllItems()
	if err != nil {
		return fmt.Errorf("品目マスタの重複確認中にエラーが発生しました: %w", err)
	}

	for _, existing := range existingList {
		existingName := utils.NormalizeItemName(existing.ItemName)
		existingNumber := utils.NormalizeText(existing.ItemNumber)

		if existingName == normName && existingNumber == normNumber {
			return fmt.Errorf(
				"品名[%s]と型式[%s]が両方一致する品目がすでに存在します（既存ID: %s）。既存品目を選択してください",
				existing.ItemName,
				existing.ItemNumber,
				existing.ItemID,
			)
		}
	}

	return nil
}
