package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"time"
)

type PurchaseOrderService interface {
	CreateOrder(order *model.PurchaseOrder) error
	CreateBulkOrders(input *model.BulkCreatePurchaseOrderInput) ([]*model.PurchaseOrder, error) // ★追加
	GetOrderByID(orderID int) (*model.PurchaseOrder, error)
	GetAllOrders() ([]model.PurchaseOrder, error)
	ReceiveOrderItem(orderID, orderItemID int, warehouseID, employeeID string) error
}

type purchaseOrderService struct {
	poRepo repository.PurchaseOrderRepository
	// stockRepo repository.StockRepository
}

// func NewPurchaseOrderService(poRepo repository.PurchaseOrderRepository, stockRepo repository.StockRepository) PurchaseOrderService {
// 	return &purchaseOrderService{
// 		poRepo: poRepo,
// 		// stockRepo: stockRepo,
// 	}
// }

func NewPurchaseOrderService(poRepo repository.PurchaseOrderRepository) PurchaseOrderService {
	return &purchaseOrderService{
		poRepo: poRepo,
	}
}

// CreateOrder 単一の発注登録処理
func (s *purchaseOrderService) CreateOrder(order *model.PurchaseOrder) error {
	if order.SupplierID == "" || order.EmployeeID == "" {
		return fmt.Errorf("仕入先および担当従業員は必須です")
	}
	if len(order.Items) == 0 {
		return fmt.Errorf("明細が1件も指定されていません")
	}

	if order.Status == "" {
		order.Status = "ORDERED"
	}

	// 各明細の送料から全体の合計送料を自動計算（指定がない場合の補完）
	if order.ShippingFee == 0 {
		var totalFee float64
		for _, item := range order.Items {
			totalFee += item.ShippingFee
		}
		order.ShippingFee = totalFee
	}

	tx := s.poRepo.GetDB().Begin()
	if tx.Error != nil {
		return fmt.Errorf("トランザクション開始エラー: %w (ID: %d)", tx.Error, order.OrderID)
	}
	defer tx.Rollback()

	if err := s.poRepo.CreateOrder(tx, order); err != nil {
		return err
	}

	return tx.Commit().Error
}

// CreateBulkOrders 一括発注登録（仕入先ごとに自動分割して作成）
func (s *purchaseOrderService) CreateBulkOrders(input *model.BulkCreatePurchaseOrderInput) ([]*model.PurchaseOrder, error) {
	if input.EmployeeID == "" {
		return nil, fmt.Errorf("発注担当者は必須です")
	}
	if len(input.Items) == 0 {
		return nil, fmt.Errorf("明細が1件も指定されていません")
	}

	// 1. 明細を SupplierID ごとにグループ化
	groupedItems := make(map[string][]model.BulkCreatePurchaseItemInput)
	for _, item := range input.Items {
		if item.SupplierID == "" {
			return nil, fmt.Errorf("全明細の仕入先を指定してください")
		}
		groupedItems[item.SupplierID] = append(groupedItems[item.SupplierID], item)
	}

	tx := s.poRepo.GetDB().Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("トランザクション開始エラー: %w", tx.Error)
	}
	defer tx.Rollback()

	var createdOrders []*model.PurchaseOrder

	// 2. 仕入先ごとに PurchaseOrder ヘッダーと明細を作成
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

		po := &model.PurchaseOrder{
			OrderDate:          input.OrderDate,
			SupplierID:         supplierID,
			EmployeeID:         input.EmployeeID,
			SiteName:           input.SiteName,
			AssignedEmployeeID: input.AssignedEmployeeID,
			ShippingFee:        totalShippingFee,
			Status:             "ORDERED",
			Notes:              input.Notes,
			Items:              poItems,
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

// ReceiveOrderItem 入荷登録処理（明細入荷処理 ＋ StockTransaction 自動入庫 ＋ 発注ステータス更新）
func (s *purchaseOrderService) ReceiveOrderItem(orderID, orderItemID int, warehouseID, employeeID string) error {
	if warehouseID == "" {
		return fmt.Errorf("入荷先倉庫IDを指定してください (ID: %d)", orderID)
	}

	// 1. 対象発注レコードの確認
	order, err := s.poRepo.GetOrderByID(orderID)
	if err != nil || order == nil {
		return fmt.Errorf("対象の発注情報が見つかりません (ID: %d)", orderID)
	}

	// 対象明細の抽出
	var targetItem *model.PurchaseOrderItem
	for i := range order.Items {
		if order.Items[i].OrderItemID == orderItemID {
			targetItem = &order.Items[i]
			break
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
	allReceived := true
	for _, item := range order.Items {
		if item.OrderItemID == orderItemID {
			continue // 今回入荷した明細
		}
		if item.ReceivedAt == nil {
			allReceived = false
			break
		}
	}

	newStatus := "PARTIAL"
	if allReceived {
		newStatus = "RECEIVED"
	}

	if err := s.poRepo.UpdateOrderStatus(tx, orderID, newStatus); err != nil {
		return fmt.Errorf("発注ステータス更新エラー: %w", err)
	}

	return tx.Commit().Error
}
