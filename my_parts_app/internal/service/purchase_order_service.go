package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"time"
)

type PurchaseOrderService interface {
	CreateOrder(order *model.PurchaseOrder) error
	GetOrderByID(orderID int) (*model.PurchaseOrder, error)
	GetAllOrders() ([]model.PurchaseOrder, error)
	ReceiveOrderItem(orderID, orderItemID int, warehouseID, employeeID string) error
}

type purchaseOrderService struct {
	poRepo    repository.PurchaseOrderRepository
	stockRepo repository.StockRepository
}

func NewPurchaseOrderService(poRepo repository.PurchaseOrderRepository, stockRepo repository.StockRepository) PurchaseOrderService {
	return &purchaseOrderService{
		poRepo:    poRepo,
		stockRepo: stockRepo,
	}
}

// CreateOrder 発注登録処理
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

	tx, err := s.poRepo.GetDB().Begin()
	if err != nil {
		return fmt.Errorf("トランザクション開始エラー: %w", err)
	}
	defer tx.Rollback()

	if err := s.poRepo.CreateOrder(tx, order); err != nil {
		return err
	}

	return tx.Commit()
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
		return fmt.Errorf("入荷先倉庫IDを指定してください")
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
	tx, err := s.poRepo.GetDB().Begin()
	if err != nil {
		return fmt.Errorf("トランザクション開始エラー: %w", err)
	}
	defer tx.Rollback()

	// (A) 明細の入荷日時を更新
	if err := s.poRepo.UpdateOrderItemReceived(tx, orderItemID, now); err != nil {
		return fmt.Errorf("明細入荷状態更新エラー: %w", err)
	}

	// (B) 在庫マスター＆履歴の更新（StockRepository の既存ロジックを呼出）
	stockTx := &model.StockTransaction{
		ItemID:          targetItem.ItemID,
		WarehouseID:     warehouseID,
		TransactionType: "入庫",
		Quantity:        targetItem.Quantity,
		ActualUnitPrice: targetItem.UnitPrice,
		EmployeeID:      employeeID,
	}

	if err := s.stockRepo.ProcessTransaction(tx, stockTx); err != nil {
		return fmt.Errorf("自動入庫処理エラー: %w", err)
	}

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

	return tx.Commit()
}
