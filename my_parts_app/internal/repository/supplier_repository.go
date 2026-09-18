package repository

import (
	"database/sql"
	"my_parts_app/internal/model"
	"time"
)

// SupplierRepository は仕入先マスタのデータ操作を抽象化するインターフェースです
type SupplierRepository interface {
	UpsertSupplier(supplier *model.Supplier) error
	GetAllSuppliers() ([]model.Supplier, error)

	// Phase 4 追加メソッド
	UpsertSupplierItem(si *model.SupplierItem) error
	GetSupplierItemsBySupplierID(supplierID string) ([]model.SupplierItem, error)
	GetSupplierItemsByItemID(itemID string) ([]model.SupplierItem, error)
	AddItemPrice(ip *model.ItemPrice) error
	GetPriceHistory(supplierID, itemID string) ([]model.ItemPrice, error)

	GetAllSupplierItems() ([]model.SupplierItem, error)
	GetAllItemPrices() ([]model.ItemPrice, error)
}

type supplierRepository struct {
	db *sql.DB
}

// NewSupplierRepository は新しい SupplierRepository を作成します
func NewSupplierRepository(db *sql.DB) SupplierRepository {
	return &supplierRepository{db: db}
}

// UpsertSupplier は仕入先マスタのレコードを挿入または更新します
func (r *supplierRepository) UpsertSupplier(s *model.Supplier) error {
	query := `
	INSERT INTO suppliers (supplier_id, supplier_name, contact_person, phone, email, notes)
	VALUES (?, ?, ?, ?, ?, ?)
	ON CONFLICT(supplier_id) DO UPDATE SET
		supplier_name = excluded.supplier_name,
		contact_person = excluded.contact_person,
		phone = excluded.phone,
		email = excluded.email,
		notes = excluded.notes;
	`
	_, err := r.db.Exec(query, s.SupplierID, s.SupplierName, s.ContactPerson, s.Phone, s.Email, s.Notes)
	return err
}

// GetAllSuppliers は仕入先マスタの全レコードを取得します
func (r *supplierRepository) GetAllSuppliers() ([]model.Supplier, error) {
	query := `SELECT supplier_id, supplier_name, COALESCE(contact_person, ''), COALESCE(phone, ''), COALESCE(email, ''), COALESCE(notes, '') FROM suppliers ORDER BY supplier_id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.Supplier, 0)
	for rows.Next() {
		var s model.Supplier
		if err := rows.Scan(&s.SupplierID, &s.SupplierName, &s.ContactPerson, &s.Phone, &s.Email, &s.Notes); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

// --- Phase 4: SupplierItem 関連 ---

func (r *supplierRepository) UpsertSupplierItem(si *model.SupplierItem) error {
	query := `
	INSERT INTO supplier_items (supplier_id, item_id, supplier_item_number, lead_time_days, min_order_qty, packing_unit_qty, is_primary)
	VALUES (?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(supplier_id, item_id) DO UPDATE SET
		supplier_item_number = excluded.supplier_item_number,
		lead_time_days = excluded.lead_time_days,
		min_order_qty = excluded.min_order_qty,
		packing_unit_qty = excluded.packing_unit_qty,
		is_primary = excluded.is_primary;
	`
	_, err := r.db.Exec(query, si.SupplierID, si.ItemID, si.SupplierItemNumber, si.LeadTimeDays, si.MinOrderQty, si.PackingUnitQty, si.IsPrimary)
	return err
}

func (r *supplierRepository) GetSupplierItemsBySupplierID(supplierID string) ([]model.SupplierItem, error) {
	// item_prices から最新の単価を JOIN して取得
	query := `
	SELECT
		si.supplier_id,
		si.item_id,
		COALESCE(si.supplier_item_number, ''),
		si.lead_time_days,
		si.min_order_qty,
		si.packing_unit_qty,
		si.is_primary,
		COALESCE(ip.purchase_price, 0) AS latest_purchase_price
	FROM supplier_items si
	LEFT JOIN (
		SELECT supplier_id, item_id, purchase_price
		FROM item_prices ip1
		WHERE start_date = (
			SELECT MAX(start_date)
			FROM item_prices ip2
			WHERE ip2.supplier_id = ip1.supplier_id AND ip2.item_id = ip1.item_id
		)
	) ip ON si.supplier_id = ip.supplier_id AND si.item_id = ip.item_id
	WHERE si.supplier_id = ?
	ORDER BY si.item_id`

	rows, err := r.db.Query(query, supplierID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.SupplierItem, 0)
	for rows.Next() {
		var si model.SupplierItem
		if err := rows.Scan(
			&si.SupplierID,
			&si.ItemID,
			&si.SupplierItemNumber,
			&si.LeadTimeDays,
			&si.MinOrderQty,
			&si.PackingUnitQty,
			&si.IsPrimary,
			&si.LatestPurchasePrice,
		); err != nil {
			return nil, err
		}
		list = append(list, si)
	}
	return list, nil
}

func (r *supplierRepository) GetSupplierItemsByItemID(itemID string) ([]model.SupplierItem, error) {
	// item_prices から最新の単価を JOIN して取得
	query := `
	SELECT
		si.supplier_id,
		si.item_id,
		COALESCE(si.supplier_item_number, ''),
		si.lead_time_days,
		si.min_order_qty,
		si.packing_unit_qty,
		si.is_primary,
		COALESCE(ip.purchase_price, 0) AS latest_purchase_price
	FROM supplier_items si
	LEFT JOIN (
		SELECT supplier_id, item_id, purchase_price
		FROM item_prices ip1
		WHERE start_date = (
			SELECT MAX(start_date)
			FROM item_prices ip2
			WHERE ip2.supplier_id = ip1.supplier_id AND ip2.item_id = ip1.item_id
		)
	) ip ON si.supplier_id = ip.supplier_id AND si.item_id = ip.item_id
	WHERE si.item_id = ?
	ORDER BY si.supplier_id`

	rows, err := r.db.Query(query, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.SupplierItem, 0)
	for rows.Next() {
		var si model.SupplierItem
		if err := rows.Scan(
			&si.SupplierID,
			&si.ItemID,
			&si.SupplierItemNumber,
			&si.LeadTimeDays,
			&si.MinOrderQty,
			&si.PackingUnitQty,
			&si.IsPrimary,
			&si.LatestPurchasePrice,
		); err != nil {
			return nil, err
		}
		list = append(list, si)
	}
	return list, nil
}

// --- Phase 4: ItemPrice (単価履歴・パターン1) 関連 ---

func (r *supplierRepository) AddItemPrice(ip *model.ItemPrice) error {
	query := `INSERT INTO item_prices (supplier_id, item_id, purchase_price, start_date, revision_reason) VALUES (?, ?, ?, ?, ?)`
	if ip.StartDate.IsZero() {
		ip.StartDate = time.Now()
	}
	_, err := r.db.Exec(query, ip.SupplierID, ip.ItemID, ip.PurchasePrice, ip.StartDate, ip.RevisionReason)
	return err
}

func (r *supplierRepository) GetPriceHistory(supplierID, itemID string) ([]model.ItemPrice, error) {
	query := `SELECT price_id, supplier_id, item_id, purchase_price, start_date, COALESCE(revision_reason, '') FROM item_prices WHERE supplier_id = ? AND item_id = ? ORDER BY start_date DESC`
	rows, err := r.db.Query(query, supplierID, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.ItemPrice, 0)
	for rows.Next() {
		var ip model.ItemPrice
		if err := rows.Scan(&ip.PriceID, &ip.SupplierID, &ip.ItemID, &ip.PurchasePrice, &ip.StartDate, &ip.RevisionReason); err != nil {
			return nil, err
		}
		list = append(list, ip)
	}
	return list, nil
}

func (r *supplierRepository) GetAllSupplierItems() ([]model.SupplierItem, error) {
	query := `
	SELECT
		si.supplier_id,
		si.item_id,
		COALESCE(si.supplier_item_number, ''),
		si.lead_time_days,
		si.min_order_qty,
		si.packing_unit_qty,
		si.is_primary,
		COALESCE(ip.purchase_price, 0) AS latest_purchase_price
	FROM supplier_items si
	LEFT JOIN (
		SELECT supplier_id, item_id, purchase_price
		FROM item_prices ip1
		WHERE start_date = (
			SELECT MAX(start_date)
			FROM item_prices ip2
			WHERE ip2.supplier_id = ip1.supplier_id AND ip2.item_id = ip1.item_id
		)
	) ip ON si.supplier_id = ip.supplier_id AND si.item_id = ip.item_id
	ORDER BY si.supplier_id, si.item_id`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.SupplierItem, 0)
	for rows.Next() {
		var item model.SupplierItem
		if err := rows.Scan(
			&item.SupplierID,
			&item.ItemID,
			&item.SupplierItemNumber,
			&item.LeadTimeDays,
			&item.MinOrderQty,
			&item.PackingUnitQty,
			&item.IsPrimary,
			&item.LatestPurchasePrice,
		); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, nil
}

func (r *supplierRepository) GetAllItemPrices() ([]model.ItemPrice, error) {
	query := `
	SELECT
		price_id,
		supplier_id,
		item_id,
		purchase_price,
		start_date,
		COALESCE(revision_reason, '')
	FROM item_prices
	ORDER BY item_id, supplier_id, start_date DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.ItemPrice, 0)
	for rows.Next() {
		var p model.ItemPrice
		if err := rows.Scan(
			&p.PriceID,
			&p.SupplierID,
			&p.ItemID,
			&p.PurchasePrice,
			&p.StartDate,
			&p.RevisionReason,
		); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}
