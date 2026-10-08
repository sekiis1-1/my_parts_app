package repository

import (
	"errors"
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/utils"
	"time"

	"gorm.io/gorm"
)

type PurchaseOrderRepository interface {
	GetDB() *gorm.DB
	CreateOrder(tx *gorm.DB, order *model.PurchaseOrder) error
	GetOrderByID(orderID int) (*model.PurchaseOrder, error)
	GetAllOrders() ([]model.PurchaseOrder, error)
	UpdateOrderItemReceived(tx *gorm.DB, orderItemID int, receivedAt time.Time) error
	UpdateOrderStatus(tx *gorm.DB, orderID int, status string) error
}

type purchaseOrderRepository struct {
	db           *gorm.DB
	supplierRepo SupplierRepository // ★ 追加: supplierRepo を保持
}

// ★ コンストラクタで supplierRepo を受け取るように変更
func NewPurchaseOrderRepository(db *gorm.DB, supplierRepo SupplierRepository) PurchaseOrderRepository {
	return &purchaseOrderRepository{
		db:           db,
		supplierRepo: supplierRepo,
	}
}

func (r *purchaseOrderRepository) GetDB() *gorm.DB {
	return r.db
}

func (r *purchaseOrderRepository) CreateOrder(tx *gorm.DB, order *model.PurchaseOrder) error {
	dbTx := tx
	if dbTx == nil {
		dbTx = r.db
	}

	po := model.PurchaseOrder{
		OrderDate:          order.OrderDate,
		SupplierID:         order.SupplierID,
		EmployeeID:         order.EmployeeID,
		SiteName:           order.SiteName,
		AssignedEmployeeID: order.AssignedEmployeeID,
		ShippingFee:        order.ShippingFee,
		Status:             order.Status,
		Notes:              order.Notes,
	}

	if err := dbTx.Create(&po).Error; err != nil {
		return fmt.Errorf("発注ヘッダー登録エラー: %w", err)
	}
	order.OrderID = po.OrderID

	for _, item := range order.Items {
		poi := model.PurchaseOrderItem{
			OrderID:     order.OrderID,
			ItemID:      item.ItemID,
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
			ShippingFee: item.ShippingFee,
			ItemNotes:   item.ItemNotes,
		}
		if err := dbTx.Create(&poi).Error; err != nil {
			return fmt.Errorf("発注明細登録エラー (ItemID: %s): %w", item.ItemID, err)
		}
		// 単価および単価履歴の自動更新処理を呼び出す
		if err := r.updateItemPrice(dbTx, order.SupplierID, item.ItemID, item.UnitPrice, order.OrderDate); err != nil {
			return fmt.Errorf("単価更新エラー (ItemID: %s): %w", item.ItemID, err)
		}
	}

	return nil
}

func (r *purchaseOrderRepository) GetOrderByID(orderID int) (*model.PurchaseOrder, error) {
	var o model.PurchaseOrder
	err := r.db.Table("purchase_orders po").
		Select(`
			po.order_id, po.order_date, po.supplier_id, s.supplier_name,
			po.employee_id, e1.employee_name, po.site_name,
			po.assigned_employee_id, e2.employee_name as assigned_employee_name,
			po.shipping_fee, po.status, po.notes
		`).
		Joins("LEFT JOIN suppliers s ON po.supplier_id = s.supplier_id").
		Joins("LEFT JOIN employees e1 ON po.employee_id = e1.employee_id").
		Joins("LEFT JOIN employees e2 ON po.assigned_employee_id = e2.employee_id").
		Where("po.order_id = ?", orderID).
		Scan(&o).Error

	if errors.Is(err, gorm.ErrRecordNotFound) || o.OrderID == 0 {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var items []model.PurchaseOrderItem
	err = r.db.Table("purchase_order_items poi").
		Select(`
			poi.order_item_id, poi.order_id, poi.item_id,
			i.maker, i.item_name, i.item_number, i.unit,
			poi.quantity, poi.unit_price, poi.shipping_fee, poi.received_at, poi.shipped_at, poi.item_notes
		`).
		Joins("LEFT JOIN items i ON poi.item_id = i.item_id").
		Where("poi.order_id = ?", orderID).
		Scan(&items).Error

	if err != nil {
		return nil, err
	}

	o.Items = items
	return &o, nil
}

func (r *purchaseOrderRepository) GetAllOrders() ([]model.PurchaseOrder, error) {
	var orders []model.PurchaseOrder
	err := r.db.Table("purchase_orders po").
		Select(`
			po.order_id, po.order_date, po.supplier_id, s.supplier_name,
			po.employee_id, e1.employee_name, po.site_name,
			po.shipping_fee, po.status, po.notes
		`).
		Joins("LEFT JOIN suppliers s ON po.supplier_id = s.supplier_id").
		Joins("LEFT JOIN employees e1 ON po.employee_id = e1.employee_id").
		Order("po.order_id DESC").
		Scan(&orders).Error

	return orders, err
}

func (r *purchaseOrderRepository) UpdateOrderItemReceived(tx *gorm.DB, orderItemID int, receivedAt time.Time) error {
	dbTx := tx
	if dbTx == nil {
		dbTx = r.db
	}

	return dbTx.Model(&model.PurchaseOrderItem{}).
		Where("order_item_id = ?", orderItemID).
		Updates(map[string]interface{}{
			"received_at": receivedAt,
			"updated_at":  time.Now(),
		}).Error
}

func (r *purchaseOrderRepository) UpdateOrderStatus(tx *gorm.DB, orderID int, status string) error {
	dbTx := tx
	if dbTx == nil {
		dbTx = r.db
	}

	return dbTx.Model(&model.PurchaseOrder{}).
		Where("order_id = ?", orderID).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
		}).Error
}

// 発注時に item_prices（単価履歴）のデータのみ更新・保存します
func (r *purchaseOrderRepository) updateItemPrice(tx *gorm.DB, supplierID, itemID interface{}, price float64, orderDate interface{}) error {
	if price <= 0 {
		return nil
	}

	itemPrice := &model.ItemPrice{
		SupplierID:     fmt.Sprintf("%v", supplierID),
		ItemID:         fmt.Sprintf("%v", itemID),
		PurchasePrice:  price,
		StartDate:      utils.ParseToDate(orderDate),
		RevisionReason: "最新仕入価格",
	}

	// 共通化した AddItemPrice に処理を委譲
	return r.supplierRepo.AddItemPrice(tx, itemPrice)
}
