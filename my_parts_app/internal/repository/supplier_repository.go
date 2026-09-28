package repository

import (
	"my_parts_app/internal/model"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SupplierRepository interface {
	UpsertSupplier(supplier *model.Supplier) error
	GetAllSuppliers() ([]model.Supplier, error)

	UpsertSupplierItem(si *model.SupplierItem) error
	GetSupplierItemsBySupplierID(supplierID string) ([]model.SupplierItem, error)
	GetSupplierItemsByItemID(itemID string) ([]model.SupplierItem, error)
	AddItemPrice(ip *model.ItemPrice) error
	GetPriceHistory(supplierID, itemID string) ([]model.ItemPrice, error)

	GetAllSupplierItems() ([]model.SupplierItem, error)
	GetAllItemPrices() ([]model.ItemPrice, error)
}

type supplierRepository struct {
	db *gorm.DB
}

func NewSupplierRepository(db *gorm.DB) SupplierRepository {
	return &supplierRepository{db: db}
}

func (r *supplierRepository) UpsertSupplier(s *model.Supplier) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "supplier_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"supplier_name", "contact_person", "phone", "email", "notes"}),
	}).Create(s).Error
}

func (r *supplierRepository) GetAllSuppliers() ([]model.Supplier, error) {
	var list []model.Supplier
	err := r.db.Order("supplier_id ASC").Find(&list).Error
	return list, err
}

func (r *supplierRepository) UpsertSupplierItem(si *model.SupplierItem) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "supplier_id"}, {Name: "item_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"supplier_item_number", "lead_time_days", "min_order_qty", "packing_unit_qty", "is_primary"}),
	}).Create(si).Error
}

const subqueryLatestPrice = `(
	SELECT supplier_id, item_id, purchase_price
	FROM item_prices ip1
	WHERE start_date = (
		SELECT MAX(start_date)
		FROM item_prices ip2
		WHERE ip2.supplier_id = ip1.supplier_id AND ip2.item_id = ip1.item_id
	)
) ip`

func (r *supplierRepository) GetSupplierItemsBySupplierID(supplierID string) ([]model.SupplierItem, error) {
	var list []model.SupplierItem
	err := r.db.Table("supplier_items si").
		Select(`
			si.supplier_id,
			si.item_id,
			si.supplier_item_number,
			si.lead_time_days,
			si.min_order_qty,
			si.packing_unit_qty,
			si.is_primary,
			COALESCE(ip.purchase_price, 0) AS latest_purchase_price
		`).
		Joins("LEFT JOIN "+subqueryLatestPrice+" ON si.supplier_id = ip.supplier_id AND si.item_id = ip.item_id").
		Where("si.supplier_id = ?", supplierID).
		Order("si.item_id ASC").
		Scan(&list).Error

	return list, err
}

func (r *supplierRepository) GetSupplierItemsByItemID(itemID string) ([]model.SupplierItem, error) {
	var list []model.SupplierItem
	err := r.db.Table("supplier_items si").
		Select(`
			si.supplier_id,
			si.item_id,
			si.supplier_item_number,
			si.lead_time_days,
			si.min_order_qty,
			si.packing_unit_qty,
			si.is_primary,
			COALESCE(ip.purchase_price, 0) AS latest_purchase_price
		`).
		Joins("LEFT JOIN "+subqueryLatestPrice+" ON si.supplier_id = ip.supplier_id AND si.item_id = ip.item_id").
		Where("si.item_id = ?", itemID).
		Order("si.supplier_id ASC").
		Scan(&list).Error

	return list, err
}

func (r *supplierRepository) AddItemPrice(ip *model.ItemPrice) error {
	if ip.StartDate.IsZero() {
		ip.StartDate = time.Now()
	}
	return r.db.Create(ip).Error
}

func (r *supplierRepository) GetPriceHistory(supplierID, itemID string) ([]model.ItemPrice, error) {
	var list []model.ItemPrice
	err := r.db.Where("supplier_id = ? AND item_id = ?", supplierID, itemID).
		Order("start_date DESC").
		Find(&list).Error
	return list, err
}

func (r *supplierRepository) GetAllSupplierItems() ([]model.SupplierItem, error) {
	var list []model.SupplierItem
	err := r.db.Table("supplier_items si").
		Select(`
			si.supplier_id,
			si.item_id,
			si.supplier_item_number,
			si.lead_time_days,
			si.min_order_qty,
			si.packing_unit_qty,
			si.is_primary,
			COALESCE(ip.purchase_price, 0) AS latest_purchase_price
		`).
		Joins("LEFT JOIN " + subqueryLatestPrice + " ON si.supplier_id = ip.supplier_id AND si.item_id = ip.item_id").
		Order("si.supplier_id ASC, si.item_id ASC").
		Scan(&list).Error

	return list, err
}

func (r *supplierRepository) GetAllItemPrices() ([]model.ItemPrice, error) {
	var list []model.ItemPrice
	err := r.db.Order("item_id ASC, supplier_id ASC, start_date DESC").Find(&list).Error
	return list, err
}
