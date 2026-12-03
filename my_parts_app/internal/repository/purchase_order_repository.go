package repository

import (
	"errors"
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/utils"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PurchaseOrderRepository interface {
	GetDB() *gorm.DB
	CreateOrder(tx *gorm.DB, order *model.PurchaseOrder) error
	GetOrderByID(orderID int) (*model.PurchaseOrder, error)
	GetAllOrders() ([]model.PurchaseOrder, error)
	GetAllOrderSites() ([]model.PurchaseOrderSite, error)
	GetAllOrderItems() ([]model.PurchaseOrderItem, error)
	UpdateOrderItemReceived(tx *gorm.DB, orderItemID int, receivedAt time.Time) error
	UpdateOrderStatus(tx *gorm.DB, orderID int, status string) error
	UpsertOrder(tx *gorm.DB, order *model.PurchaseOrder) error
	UpsertOrderSite(tx *gorm.DB, site *model.PurchaseOrderSite) error
	UpsertOrderItem(tx *gorm.DB, item *model.PurchaseOrderItem) error
}

type purchaseOrderRepository struct {
	db           *gorm.DB
	supplierRepo SupplierRepository
}

func NewPurchaseOrderRepository(db *gorm.DB, supplierRepo SupplierRepository) PurchaseOrderRepository {
	return &purchaseOrderRepository{
		db:           db,
		supplierRepo: supplierRepo,
	}
}

// WithTx は指定されたトランザクションをバインドしたリポジトリを返します
func (r *purchaseOrderRepository) WithTx(tx *gorm.DB) PurchaseOrderRepository {
	if tx == nil {
		return r
	}
	supRepo := r.supplierRepo
	if tc, ok := r.supplierRepo.(interface{ WithTx(*gorm.DB) SupplierRepository }); ok {
		supRepo = tc.WithTx(tx)
	}
	return &purchaseOrderRepository{
		db:           tx,
		supplierRepo: supRepo,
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

	// 日付フォーマットを YYYY-MM-DD に統一（和暦・スラッシュ区切り対策）
	normalizedOrderDate := utils.ParseToDate(order.OrderDate).Format("2006-01-02")

	// 1. ヘッダー登録
	po := model.PurchaseOrder{
		OrderDate:   normalizedOrderDate,
		SupplierID:  utils.NormalizeText(order.SupplierID),
		EmployeeID:  utils.NormalizeText(order.EmployeeID),
		ShippingFee: order.ShippingFee,
		Status:      utils.DefaultIfEmpty(order.Status, "ORDERED"),
		Notes:       strings.TrimSpace(order.Notes),
	}

	if err := dbTx.Create(&po).Error; err != nil {
		return fmt.Errorf("発注ヘッダー登録エラー: %w", err)
	}
	order.OrderID = po.OrderID

	// 2. 現場グループおよび明細の登録
	for i := range order.Sites {
		site := &order.Sites[i]

		var siteIDPtr *int
		if site.SiteName != "" || site.AssignedEmployeeID != "" {
			pos := model.PurchaseOrderSite{
				OrderID:            order.OrderID,
				SiteName:           utils.NormalizeSymbols(site.SiteName),
				AssignedEmployeeID: utils.NormalizeText(site.AssignedEmployeeID),
			}
			if err := dbTx.Create(&pos).Error; err != nil {
				return fmt.Errorf("発注現場登録エラー (現場名: %s): %w", site.SiteName, err)
			}
			site.OrderSiteID = pos.OrderSiteID
			siteIDPtr = &pos.OrderSiteID
		}

		for j := range site.Items {
			item := &site.Items[j]
			normalizedItemID := utils.NormalizeText(item.ItemID)

			poi := model.PurchaseOrderItem{
				OrderID:     order.OrderID,
				OrderSiteID: siteIDPtr,
				ItemID:      normalizedItemID,
				Quantity:    item.Quantity,
				UnitPrice:   item.UnitPrice,
				ShippingFee: item.ShippingFee,
				ItemNotes:   strings.TrimSpace(item.ItemNotes),
			}
			if err := dbTx.Create(&poi).Error; err != nil {
				return fmt.Errorf("発注明細登録エラー (ItemID: %s): %w", normalizedItemID, err)
			}
			item.OrderItemID = poi.OrderItemID

			// 単価履歴（item_prices）更新（すでに utils.ParseToDate を利用中）
			if err := r.updateItemPrice(dbTx, po.SupplierID, normalizedItemID, item.UnitPrice, normalizedOrderDate); err != nil {
				return fmt.Errorf("単価更新エラー (ItemID: %s): %w", normalizedItemID, err)
			}
		}
	}

	return nil
}

func (r *purchaseOrderRepository) GetOrderByID(orderID int) (*model.PurchaseOrder, error) {
	var o model.PurchaseOrder

	// 1. ヘッダー取得
	err := r.db.Table("purchase_orders po").
		Select(`po.order_id, po.order_date, po.supplier_id, s.supplier_name,
				po.employee_id, e.employee_name, po.shipping_fee, po.status, po.notes,
				po.created_at, po.updated_at`).
		Joins("LEFT JOIN suppliers s ON po.supplier_id = s.supplier_id").
		Joins("LEFT JOIN employees e ON po.employee_id = e.employee_id").
		Where("po.order_id = ?", orderID).
		Scan(&o).Error

	if errors.Is(err, gorm.ErrRecordNotFound) || o.OrderID == 0 {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// 2. 現場グループ一覧取得
	var sites []model.PurchaseOrderSite
	err = r.db.Table("purchase_order_sites pos").
		Select(`pos.order_site_id, pos.order_id, pos.site_name,
				pos.assigned_employee_id, e.employee_name as assigned_employee_name,
				pos.created_at, pos.updated_at`).
		Joins("LEFT JOIN employees e ON pos.assigned_employee_id = e.employee_id").
		Where("pos.order_id = ?", orderID).
		Scan(&sites).Error

	if err != nil {
		return nil, err
	}

	// 3. 各現場ごとの明細取得
	for i := range sites {
		var items []model.PurchaseOrderItem
		err = r.db.Table("purchase_order_items poi").
			Select(`poi.order_item_id, poi.order_id, poi.order_site_id, poi.item_id,
					COALESCE(NULLIF(poi.maker, ''), i.maker, '') AS maker,
					COALESCE(NULLIF(poi.item_name, ''), i.item_name, '') AS item_name,
					COALESCE(NULLIF(poi.item_number, ''), i.item_number, '') AS item_number,
					COALESCE(NULLIF(poi.unit, ''), i.unit, '') AS unit,
					poi.quantity, poi.unit_price, poi.shipping_fee, poi.received_at, poi.shipped_at, poi.item_notes,
					poi.created_at, poi.updated_at`).
			Joins("LEFT JOIN items i ON poi.item_id = i.item_id").
			Where("poi.order_site_id = ?", sites[i].OrderSiteID).
			Scan(&items).Error

		if err != nil {
			return nil, err
		}
		sites[i].Items = items
	}

	// 4. 現場指定なし（order_site_id IS NULL）の在庫用明細を取得し、「在庫用グループ」として結合
	var unassignedItems []model.PurchaseOrderItem
	err = r.db.Table("purchase_order_items poi").
		Select(`poi.order_item_id, poi.order_id, poi.order_site_id, poi.item_id,
				COALESCE(NULLIF(poi.maker, ''), i.maker, '') AS maker,
				COALESCE(NULLIF(poi.item_name, ''), i.item_name, '') AS item_name,
				COALESCE(NULLIF(poi.item_number, ''), i.item_number, '') AS item_number,
				COALESCE(NULLIF(poi.unit, ''), i.unit, '') AS unit,
				poi.quantity, poi.unit_price, poi.shipping_fee, poi.received_at, poi.shipped_at, poi.item_notes,
				poi.created_at, poi.updated_at`).
		Joins("LEFT JOIN items i ON poi.item_id = i.item_id").
		Where("poi.order_id = ? AND poi.order_site_id IS NULL", orderID).
		Scan(&unassignedItems).Error

	if err == nil && len(unassignedItems) > 0 {
		sites = append(sites, model.PurchaseOrderSite{
			SiteName: "（現場指定なし / 在庫補充）",
			Items:    unassignedItems,
		})
	}

	o.Sites = sites
	return &o, nil
}

func (r *purchaseOrderRepository) GetAllOrders() ([]model.PurchaseOrder, error) {
	var orders []model.PurchaseOrder
	err := r.db.Table("purchase_orders po").
		Select(`
			po.order_id,
			po.order_date,
			po.supplier_id,
			COALESCE(s.supplier_name, '') AS supplier_name,
			po.employee_id,
			COALESCE(e.employee_name, '') AS employee_name,
			po.shipping_fee,
			po.status,
			po.notes,
			po.created_at,
			po.updated_at
		`).
		Joins("LEFT JOIN suppliers s ON TRIM(po.supplier_id) = TRIM(s.supplier_id)").
		Joins("LEFT JOIN employees e ON TRIM(po.employee_id) = TRIM(e.employee_id)").
		Order("po.order_id DESC").
		Scan(&orders).Error
	if err != nil {
		return nil, err
	}
	return orders, nil
}

// GetAllOrderSites は全発注現場グループを日時・担当者名付きで一括取得します
func (r *purchaseOrderRepository) GetAllOrderSites() ([]model.PurchaseOrderSite, error) {
	var sites []model.PurchaseOrderSite
	err := r.db.Table("purchase_order_sites pos").
		Select(`
			pos.order_site_id,
			pos.order_id,
			pos.site_name,
			pos.assigned_employee_id,
			COALESCE(e.employee_name, '') AS assigned_employee_name,
			pos.created_at,
			pos.updated_at
		`).
		Joins("LEFT JOIN employees e ON TRIM(pos.assigned_employee_id) = TRIM(e.employee_id)").
		Order("pos.order_id DESC, pos.order_site_id ASC").
		Scan(&sites).Error
	if err != nil {
		return nil, err
	}
	return sites, nil
}

// GetAllOrderItems は全発注明細を日時・品目スナップショット付きで一括取得します
func (r *purchaseOrderRepository) GetAllOrderItems() ([]model.PurchaseOrderItem, error) {
	var items []model.PurchaseOrderItem
	err := r.db.Table("purchase_order_items poi").
		Select(`
			poi.order_item_id,
			poi.order_id,
			poi.order_site_id,
			poi.item_id,
			poi.quantity,
			poi.unit_price,
			poi.shipping_fee,
			poi.received_at,
			poi.shipped_at,
			poi.item_notes,
			poi.created_at,
			poi.updated_at,
			COALESCE(NULLIF(poi.maker, ''), i.maker, '') AS maker,
			COALESCE(NULLIF(poi.item_name, ''), i.item_name, '') AS item_name,
			COALESCE(NULLIF(poi.item_number, ''), i.item_number, '') AS item_number,
			COALESCE(NULLIF(poi.unit, ''), i.unit, '') AS unit
		`).
		Joins("LEFT JOIN items i ON TRIM(poi.item_id) = TRIM(i.item_id)").
		Order("poi.order_id DESC, poi.order_item_id ASC").
		Scan(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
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

func (r *purchaseOrderRepository) UpsertOrder(tx *gorm.DB, order *model.PurchaseOrder) error {
	dbTx := tx
	if dbTx == nil {
		dbTx = r.db
	}
	if order.OrderID > 0 {
		updatedAt := order.UpdatedAt
		if updatedAt.IsZero() {
			updatedAt = time.Now()
		}
		return dbTx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "order_id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"order_date":   order.OrderDate,
				"supplier_id":  order.SupplierID,
				"employee_id":  order.EmployeeID,
				"shipping_fee": order.ShippingFee,
				"status":       order.Status,
				"notes":        order.Notes,
				"updated_at":   updatedAt,
			}),
		}).Create(order).Error
	}
	return dbTx.Create(order).Error
}

func (r *purchaseOrderRepository) UpsertOrderSite(tx *gorm.DB, site *model.PurchaseOrderSite) error {
	dbTx := tx
	if dbTx == nil {
		dbTx = r.db
	}
	if site.OrderSiteID > 0 {
		updatedAt := site.UpdatedAt
		if updatedAt.IsZero() {
			updatedAt = time.Now()
		}
		return dbTx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "order_site_id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"order_id":             site.OrderID,
				"site_name":            site.SiteName,
				"assigned_employee_id": site.AssignedEmployeeID,
				"updated_at":           updatedAt,
			}),
		}).Create(site).Error
	}
	return dbTx.Create(site).Error
}

func (r *purchaseOrderRepository) UpsertOrderItem(tx *gorm.DB, item *model.PurchaseOrderItem) error {
	dbTx := tx
	if dbTx == nil {
		dbTx = r.db
	}
	if item.OrderItemID > 0 {
		updatedAt := item.UpdatedAt
		if updatedAt.IsZero() {
			updatedAt = time.Now()
		}
		updates := map[string]interface{}{
			"order_id":      item.OrderID,
			"order_site_id": item.OrderSiteID,
			"item_id":       item.ItemID,
			"quantity":      item.Quantity,
			"unit_price":    item.UnitPrice,
			"shipping_fee":  item.ShippingFee,
			"received_at":   item.ReceivedAt,
			"shipped_at":    item.ShippedAt,
			"item_notes":    item.ItemNotes,
			"updated_at":    updatedAt,
		}
		if item.Maker != "" {
			updates["maker"] = item.Maker
		}
		if item.ItemName != "" {
			updates["item_name"] = item.ItemName
		}
		if item.ItemNumber != "" {
			updates["item_number"] = item.ItemNumber
		}
		if item.Unit != "" {
			updates["unit"] = item.Unit
		}
		return dbTx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "order_item_id"}},
			DoUpdates: clause.Assignments(updates),
		}).Create(item).Error
	}
	return dbTx.Create(item).Error
}
