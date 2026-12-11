package repository

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/utils"
	"strings"
	"time"

	"github.com/cockroachdb/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PurchaseOrderRepository interface {
	GetDB() *gorm.DB
	CreateOrder(tx *gorm.DB, order *model.PurchaseOrder) error
	UpdateOrder(tx *gorm.DB, existingOrder *model.PurchaseOrder, updatedOrder *model.PurchaseOrder) error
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
		return errors.Wrap(err, "発注ヘッダー登録エラー")
	}
	order.OrderID = po.OrderID
	order.OrderDate = po.OrderDate
	order.SupplierID = po.SupplierID
	order.EmployeeID = po.EmployeeID
	order.Status = po.Status
	order.Notes = po.Notes
	order.CreatedAt = po.CreatedAt
	order.UpdatedAt = po.UpdatedAt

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
				return errors.Wrapf(err, "発注現場登録エラー (現場名: %s)", site.SiteName)
			}
			site.OrderSiteID = pos.OrderSiteID
			site.OrderID = pos.OrderID
			site.SiteName = pos.SiteName
			site.AssignedEmployeeID = pos.AssignedEmployeeID
			site.CreatedAt = pos.CreatedAt
			site.UpdatedAt = pos.UpdatedAt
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
				Maker:       strings.TrimSpace(item.Maker),
				ItemName:    strings.TrimSpace(item.ItemName),
				ItemNumber:  strings.TrimSpace(item.ItemNumber),
				Unit:        strings.TrimSpace(item.Unit),
			}
			if err := dbTx.Create(&poi).Error; err != nil {
				return errors.Wrapf(err, "発注明細登録エラー (ItemID: %s)", normalizedItemID)
			}
			item.OrderItemID = poi.OrderItemID
			item.OrderID = poi.OrderID
			item.OrderSiteID = poi.OrderSiteID
			item.ItemID = poi.ItemID
			item.ItemNotes = poi.ItemNotes
			item.Maker = poi.Maker
			item.ItemName = poi.ItemName
			item.ItemNumber = poi.ItemNumber
			item.Unit = poi.Unit
			item.CreatedAt = poi.CreatedAt
			item.UpdatedAt = poi.UpdatedAt

			// 仕入先取扱品目（supplier_items）を自動紐付け（既存設定は保持）
			if r.supplierRepo != nil {
				if err := r.supplierRepo.EnsureSupplierItem(dbTx, po.SupplierID, normalizedItemID); err != nil {
					return errors.Wrapf(err, "仕入先取扱紐付けエラー (ItemID: %s)", normalizedItemID)
				}
			}

			// 単価履歴（item_prices）更新（すでに utils.ParseToDate を利用中）
			if err := r.updateItemPrice(dbTx, po.SupplierID, normalizedItemID, item.UnitPrice, normalizedOrderDate); err != nil {
				return errors.Wrapf(err, "単価更新エラー (ItemID: %s)", normalizedItemID)
			}
		}
	}

	return nil
}

// UpdateOrder は既存発注のヘッダー・現場グループ・明細を一括更新します
func (r *purchaseOrderRepository) UpdateOrder(tx *gorm.DB, existingOrder *model.PurchaseOrder, updatedOrder *model.PurchaseOrder) error {
	dbTx := tx
	if dbTx == nil {
		dbTx = r.db
	}

	normalizedOrderDate := utils.ParseToDate(updatedOrder.OrderDate).Format("2006-01-02")

	var existingItems []model.PurchaseOrderItem
	if err := dbTx.Where("order_id = ?", existingOrder.OrderID).Find(&existingItems).Error; err != nil {
		return errors.Wrapf(err, "既存明細取得エラー (OrderID: %d)", existingOrder.OrderID)
	}
	existingByID := make(map[int]model.PurchaseOrderItem, len(existingItems))
	for _, it := range existingItems {
		existingByID[it.OrderItemID] = it
	}

	keptIDs := make(map[int]bool)
	now := time.Now()
	var totalShippingFee float64
	totalCount := 0
	receivedCount := 0

	for i := range updatedOrder.Sites {
		site := &updatedOrder.Sites[i]
		normalizedSiteName := utils.NormalizeSymbols(site.SiteName)
		normalizedAssignedEmp := utils.NormalizeText(site.AssignedEmployeeID)

		var siteIDPtr *int
		if site.OrderSiteID > 0 {
			res := dbTx.Model(&model.PurchaseOrderSite{}).
				Where("order_site_id = ? AND order_id = ?", site.OrderSiteID, existingOrder.OrderID).
				Updates(map[string]interface{}{
					"site_name":            normalizedSiteName,
					"assigned_employee_id": normalizedAssignedEmp,
					"updated_at":           now,
				})
			if res.Error != nil {
				return errors.Wrapf(res.Error, "発注現場更新エラー (OrderSiteID: %d)", site.OrderSiteID)
			}
			if res.RowsAffected == 0 {
				return errors.Errorf("指定された現場グループが見つかりません (OrderSiteID: %d)", site.OrderSiteID)
			}
			idCopy := site.OrderSiteID
			siteIDPtr = &idCopy
		} else if normalizedSiteName != "" || normalizedAssignedEmp != "" {
			pos := model.PurchaseOrderSite{
				OrderID:            existingOrder.OrderID,
				SiteName:           normalizedSiteName,
				AssignedEmployeeID: normalizedAssignedEmp,
			}
			if err := dbTx.Create(&pos).Error; err != nil {
				return errors.Wrapf(err, "発注現場追加エラー (OrderID: %d, SiteName: %s)", existingOrder.OrderID, normalizedSiteName)
			}
			site.OrderSiteID = pos.OrderSiteID
			idCopy := pos.OrderSiteID
			siteIDPtr = &idCopy
		}

		for j := range site.Items {
			item := &site.Items[j]
			normalizedItemID := utils.NormalizeText(item.ItemID)
			trimmedNotes := strings.TrimSpace(item.ItemNotes)

			if item.OrderItemID > 0 {
				prev, ok := existingByID[item.OrderItemID]
				if !ok {
					return errors.Errorf("指定された明細IDが対象の発注に存在しません (OrderItemID: %d)", item.OrderItemID)
				}
				keptIDs[item.OrderItemID] = true

				if prev.ReceivedAt != nil {
					if err := dbTx.Model(&model.PurchaseOrderItem{}).
						Where("order_item_id = ? AND order_id = ?", item.OrderItemID, existingOrder.OrderID).
						Updates(map[string]interface{}{
							"item_notes": trimmedNotes,
							"updated_at": now,
						}).Error; err != nil {
						return errors.Wrapf(err, "入荷済明細備考更新エラー (OrderItemID: %d)", item.OrderItemID)
					}
					totalShippingFee += prev.ShippingFee
					totalCount++
					receivedCount++
					continue
				}

				if err := dbTx.Model(&model.PurchaseOrderItem{}).
					Where("order_item_id = ? AND order_id = ?", item.OrderItemID, existingOrder.OrderID).
					Updates(map[string]interface{}{
						"order_site_id": siteIDPtr,
						"item_id":       normalizedItemID,
						"quantity":      item.Quantity,
						"unit_price":    item.UnitPrice,
						"shipping_fee":  item.ShippingFee,
						"item_notes":    trimmedNotes,
						"maker":         strings.TrimSpace(item.Maker),
						"item_name":     strings.TrimSpace(item.ItemName),
						"item_number":   strings.TrimSpace(item.ItemNumber),
						"unit":          strings.TrimSpace(item.Unit),
						"updated_at":    now,
					}).Error; err != nil {
					return errors.Wrapf(err, "発注明細更新エラー (OrderItemID: %d)", item.OrderItemID)
				}
				totalShippingFee += item.ShippingFee
				totalCount++
			} else {
				poi := model.PurchaseOrderItem{
					OrderID:     existingOrder.OrderID,
					OrderSiteID: siteIDPtr,
					ItemID:      normalizedItemID,
					Quantity:    item.Quantity,
					UnitPrice:   item.UnitPrice,
					ShippingFee: item.ShippingFee,
					ItemNotes:   trimmedNotes,
					Maker:       strings.TrimSpace(item.Maker),
					ItemName:    strings.TrimSpace(item.ItemName),
					ItemNumber:  strings.TrimSpace(item.ItemNumber),
					Unit:        strings.TrimSpace(item.Unit),
				}
				if err := dbTx.Create(&poi).Error; err != nil {
					return errors.Wrapf(err, "発注明細追加エラー (ItemID: %s)", normalizedItemID)
				}
				item.OrderItemID = poi.OrderItemID
				totalShippingFee += poi.ShippingFee
				totalCount++
			}

			if r.supplierRepo != nil {
				if err := r.supplierRepo.EnsureSupplierItem(dbTx, existingOrder.SupplierID, normalizedItemID); err != nil {
					return errors.Wrapf(err, "仕入先取扱紐付けエラー (ItemID: %s)", normalizedItemID)
				}
			}
			if err := r.updateItemPrice(dbTx, existingOrder.SupplierID, normalizedItemID, item.UnitPrice, normalizedOrderDate); err != nil {
				return errors.Wrapf(err, "単価更新エラー (ItemID: %s)", normalizedItemID)
			}
		}
	}

	// 削除された未入荷明細をDBから削除
	for _, prev := range existingItems {
		if !keptIDs[prev.OrderItemID] {
			if prev.ReceivedAt != nil {
				return errors.Errorf("入荷済みの明細は削除できません (OrderItemID: %d)", prev.OrderItemID)
			}
			if err := dbTx.Where("order_item_id = ? AND order_id = ? AND received_at IS NULL", prev.OrderItemID, existingOrder.OrderID).
				Delete(&model.PurchaseOrderItem{}).Error; err != nil {
				return errors.Wrapf(err, "発注明細削除エラー (OrderItemID: %d)", prev.OrderItemID)
			}
		}
	}

	// 明細が空になった現場グループを整理
	if err := dbTx.Exec(
		`DELETE FROM purchase_order_sites
		 WHERE order_id = ? AND order_site_id NOT IN (
			SELECT DISTINCT order_site_id FROM purchase_order_items WHERE order_id = ? AND order_site_id IS NOT NULL
		 )`,
		existingOrder.OrderID, existingOrder.OrderID,
	).Error; err != nil {
		return errors.Wrapf(err, "空現場グループ整理エラー (OrderID: %d)", existingOrder.OrderID)
	}

	newStatus := "ORDERED"
	if totalCount > 0 && receivedCount == totalCount {
		newStatus = "RECEIVED"
	} else if receivedCount > 0 {
		newStatus = "PARTIAL"
	}

	if err := dbTx.Model(&model.PurchaseOrder{}).
		Where("order_id = ?", existingOrder.OrderID).
		Updates(map[string]interface{}{
			"order_date":   normalizedOrderDate,
			"notes":        strings.TrimSpace(updatedOrder.Notes),
			"shipping_fee": totalShippingFee,
			"status":       newStatus,
			"updated_at":   now,
		}).Error; err != nil {
		return errors.Wrapf(err, "発注ヘッダー更新エラー (OrderID: %d)", existingOrder.OrderID)
	}

	return nil
}

func (r *purchaseOrderRepository) GetOrderByID(orderID int) (*model.PurchaseOrder, error) {
	var o model.PurchaseOrder

	// 1. ヘッダー取得
	err := r.db.Table("purchase_orders po").
		Select(`po.order_id, po.order_date, po.supplier_id, COALESCE(s.supplier_name, '') AS supplier_name,
				po.employee_id, COALESCE(e.employee_name, '') AS employee_name, po.shipping_fee, po.status, po.notes,
				po.created_at, po.updated_at`).
		Joins("LEFT JOIN suppliers s ON TRIM(po.supplier_id) = TRIM(s.supplier_id)").
		Joins("LEFT JOIN employees e ON TRIM(po.employee_id) = TRIM(e.employee_id)").
		Where("po.order_id = ?", orderID).
		Scan(&o).Error

	if errors.Is(err, gorm.ErrRecordNotFound) || o.OrderID == 0 {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrapf(err, "発注ヘッダー取得エラー (OrderID: %d)", orderID)
	}

	// 2. 現場グループ一覧取得
	sites := make([]model.PurchaseOrderSite, 0)
	err = r.db.Table("purchase_order_sites pos").
		Select(`pos.order_site_id, pos.order_id, pos.site_name,
				pos.assigned_employee_id, COALESCE(e.employee_name, '') AS assigned_employee_name,
				pos.created_at, pos.updated_at`).
		Joins("LEFT JOIN employees e ON TRIM(pos.assigned_employee_id) = TRIM(e.employee_id)").
		Where("pos.order_id = ?", orderID).
		Order("pos.order_site_id ASC").
		Scan(&sites).Error

	if err != nil {
		return nil, errors.Wrapf(err, "発注現場一覧取得エラー (OrderID: %d)", orderID)
	}

	// 3. 各現場ごとの明細取得
	for i := range sites {
		items := make([]model.PurchaseOrderItem, 0)
		err = r.db.Table("purchase_order_items poi").
			Select(`poi.order_item_id, poi.order_id, poi.order_site_id, poi.item_id,
					COALESCE(NULLIF(poi.maker, ''), i.maker, '') AS maker,
					COALESCE(NULLIF(poi.item_name, ''), i.item_name, '') AS item_name,
					COALESCE(NULLIF(poi.item_number, ''), i.item_number, '') AS item_number,
					COALESCE(NULLIF(poi.unit, ''), i.unit, '') AS unit,
					poi.quantity, poi.unit_price, poi.shipping_fee, poi.received_at, poi.shipped_at, poi.item_notes,
					poi.created_at, poi.updated_at`).
			Joins("LEFT JOIN items i ON TRIM(poi.item_id) = TRIM(i.item_id)").
			Where("poi.order_site_id = ?", sites[i].OrderSiteID).
			Order("poi.order_item_id ASC").
			Scan(&items).Error

		if err != nil {
			return nil, errors.Wrapf(err, "現場別発注明細取得エラー (OrderID: %d, OrderSiteID: %d)", orderID, sites[i].OrderSiteID)
		}
		sites[i].Items = items
	}

	// 4. 現場指定なし（order_site_id IS NULL）の在庫用明細を取得し、「在庫用グループ」として結合
	unassignedItems := make([]model.PurchaseOrderItem, 0)
	err = r.db.Table("purchase_order_items poi").
		Select(`poi.order_item_id, poi.order_id, poi.order_site_id, poi.item_id,
				COALESCE(NULLIF(poi.maker, ''), i.maker, '') AS maker,
				COALESCE(NULLIF(poi.item_name, ''), i.item_name, '') AS item_name,
				COALESCE(NULLIF(poi.item_number, ''), i.item_number, '') AS item_number,
				COALESCE(NULLIF(poi.unit, ''), i.unit, '') AS unit,
				poi.quantity, poi.unit_price, poi.shipping_fee, poi.received_at, poi.shipped_at, poi.item_notes,
				poi.created_at, poi.updated_at`).
		Joins("LEFT JOIN items i ON TRIM(poi.item_id) = TRIM(i.item_id)").
		Where("poi.order_id = ? AND poi.order_site_id IS NULL", orderID).
		Order("poi.order_item_id ASC").
		Scan(&unassignedItems).Error
	if err != nil {
		return nil, errors.Wrapf(err, "在庫補充発注明細取得エラー (OrderID: %d)", orderID)
	}

	if len(unassignedItems) > 0 {
		sites = append(sites, model.PurchaseOrderSite{
			SiteName: "（現場指定なし / 在庫補充）",
			Items:    unassignedItems,
		})
	}

	o.Sites = sites
	return &o, nil
}

func (r *purchaseOrderRepository) GetAllOrders() ([]model.PurchaseOrder, error) {
	orders := make([]model.PurchaseOrder, 0)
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
		return nil, errors.Wrap(err, "全発注取得エラー")
	}
	return orders, nil
}

// GetAllOrderSites は全発注現場グループを日時・担当者名付きで一括取得します
func (r *purchaseOrderRepository) GetAllOrderSites() ([]model.PurchaseOrderSite, error) {
	sites := make([]model.PurchaseOrderSite, 0)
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
		return nil, errors.Wrap(err, "全発注現場グループ取得エラー")
	}
	return sites, nil
}

// GetAllOrderItems は全発注明細を日時・品目スナップショット付きで一括取得します
func (r *purchaseOrderRepository) GetAllOrderItems() ([]model.PurchaseOrderItem, error) {
	items := make([]model.PurchaseOrderItem, 0)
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
		return nil, errors.Wrap(err, "全発注明細取得エラー")
	}
	return items, nil
}
func (r *purchaseOrderRepository) UpdateOrderItemReceived(tx *gorm.DB, orderItemID int, receivedAt time.Time) error {
	dbTx := tx
	if dbTx == nil {
		dbTx = r.db
	}

	res := dbTx.Model(&model.PurchaseOrderItem{}).
		Where("order_item_id = ? AND received_at IS NULL", orderItemID).
		Updates(map[string]interface{}{
			"received_at": receivedAt,
			"updated_at":  time.Now(),
		})
	if res.Error != nil {
		return errors.Wrapf(res.Error, "明細入荷日時更新エラー (OrderItemID: %d)", orderItemID)
	}
	if res.RowsAffected == 0 {
		return errors.Errorf("指定された明細はすでに入荷処理済みか存在しません (OrderItemID: %d)", orderItemID)
	}
	return nil
}

func (r *purchaseOrderRepository) UpdateOrderStatus(tx *gorm.DB, orderID int, status string) error {
	dbTx := tx
	if dbTx == nil {
		dbTx = r.db
	}

	if err := dbTx.Model(&model.PurchaseOrder{}).
		Where("order_id = ?", orderID).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
		}).Error; err != nil {
		return errors.Wrapf(err, "発注ステータス更新エラー (OrderID: %d, Status: %s)", orderID, status)
	}
	return nil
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
		if err := dbTx.Clauses(clause.OnConflict{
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
		}).Create(order).Error; err != nil {
			return errors.Wrapf(err, "発注ヘッダーUpsertエラー (OrderID: %d)", order.OrderID)
		}
		return nil
	}
	if err := dbTx.Create(order).Error; err != nil {
		return errors.Wrap(err, "発注ヘッダー作成エラー")
	}
	return nil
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
		if err := dbTx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "order_site_id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"order_id":             site.OrderID,
				"site_name":            site.SiteName,
				"assigned_employee_id": site.AssignedEmployeeID,
				"updated_at":           updatedAt,
			}),
		}).Create(site).Error; err != nil {
			return errors.Wrapf(err, "発注現場Upsertエラー (OrderSiteID: %d)", site.OrderSiteID)
		}
		return nil
	}
	if err := dbTx.Create(site).Error; err != nil {
		return errors.Wrapf(err, "発注現場作成エラー (OrderID: %d)", site.OrderID)
	}
	return nil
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
		if err := dbTx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "order_item_id"}},
			DoUpdates: clause.Assignments(updates),
		}).Create(item).Error; err != nil {
			return errors.Wrapf(err, "発注明細Upsertエラー (OrderItemID: %d)", item.OrderItemID)
		}
		return nil
	}
	if err := dbTx.Create(item).Error; err != nil {
		return errors.Wrapf(err, "発注明細作成エラー (OrderID: %d, ItemID: %s)", item.OrderID, item.ItemID)
	}
	return nil
}
