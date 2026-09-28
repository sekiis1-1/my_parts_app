package repository

import (
	"database/sql"
	"fmt"
	"my_parts_app/internal/model"
	"time"
)

type PurchaseOrderRepository interface {
	GetDB() *sql.DB
	CreateOrder(tx *sql.Tx, order *model.PurchaseOrder) error
	GetOrderByID(orderID int) (*model.PurchaseOrder, error)
	GetAllOrders() ([]model.PurchaseOrder, error)
	UpdateOrderItemReceived(tx *sql.Tx, orderItemID int, receivedAt time.Time) error
	UpdateOrderStatus(tx *sql.Tx, orderID int, status string) error
}

type purchaseOrderRepository struct {
	db *sql.DB
}

func NewPurchaseOrderRepository(db *sql.DB) PurchaseOrderRepository {
	return &purchaseOrderRepository{db: db}
}

func (r *purchaseOrderRepository) GetDB() *sql.DB {
	return r.db
}

func (r *purchaseOrderRepository) CreateOrder(tx *sql.Tx, order *model.PurchaseOrder) error {
	queryOrder := `
		INSERT INTO purchase_orders (
			order_date, supplier_id, employee_id, site_name, assigned_employee_id, shipping_fee, status, notes
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	res, err := tx.Exec(queryOrder,
		order.OrderDate,
		order.SupplierID,
		order.EmployeeID,
		order.SiteName,
		order.AssignedEmployeeID,
		order.ShippingFee,
		order.Status,
		order.Notes,
	)
	if err != nil {
		return fmt.Errorf("発注ヘッダー登録エラー: %w", err)
	}

	orderID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	order.OrderID = int(orderID)

	// shipping_fee を INSERT に追加
	queryItem := `
		INSERT INTO purchase_order_items (
			order_id, item_id, quantity, unit_price, shipping_fee, item_notes
		) VALUES (?, ?, ?, ?, ?, ?)`

	stmt, err := tx.Prepare(queryItem)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, item := range order.Items {
		_, err := stmt.Exec(
			order.OrderID,
			item.ItemID,
			item.Quantity,
			item.UnitPrice,
			item.ShippingFee, // ★追加
			item.ItemNotes,
		)
		if err != nil {
			return fmt.Errorf("発注明細登録エラー (ItemID: %s): %w", item.ItemID, err)
		}
	}

	return nil
}

func (r *purchaseOrderRepository) GetOrderByID(orderID int) (*model.PurchaseOrder, error) {
	queryOrder := `
		SELECT 
			po.order_id, po.order_date, po.supplier_id, COALESCE(s.supplier_name, ''),
			po.employee_id, COALESCE(e1.employee_name, ''), po.site_name,
			po.assigned_employee_id, COALESCE(e2.employee_name, ''),
			po.shipping_fee, po.status, COALESCE(po.notes, '')
		FROM purchase_orders po
		LEFT JOIN suppliers s ON po.supplier_id = s.supplier_id
		LEFT JOIN employees e1 ON po.employee_id = e1.employee_id
		LEFT JOIN employees e2 ON po.assigned_employee_id = e2.employee_id
		WHERE po.order_id = ?`

	var o model.PurchaseOrder
	err := r.db.QueryRow(queryOrder, orderID).Scan(
		&o.OrderID, &o.OrderDate, &o.SupplierID, &o.SupplierName,
		&o.EmployeeID, &o.EmployeeName, &o.SiteName,
		&o.AssignedEmployeeID, &o.AssignedEmployeeName,
		&o.ShippingFee, &o.Status, &o.Notes,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// poi.shipping_fee を SELECT に追加
	queryItems := `
		SELECT
			poi.order_item_id, poi.order_id, poi.item_id,
			COALESCE(i.maker, ''), COALESCE(i.item_name, ''), COALESCE(i.item_number, ''), COALESCE(i.unit, ''),
			poi.quantity, poi.unit_price, poi.shipping_fee, poi.received_at, poi.shipped_at, COALESCE(poi.item_notes, '')
		FROM purchase_order_items poi
		LEFT JOIN items i ON poi.item_id = i.item_id
		WHERE poi.order_id = ?`

	rows, err := r.db.Query(queryItems, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item model.PurchaseOrderItem
		var receivedAt, shippedAt sql.NullTime

		err := rows.Scan(
			&item.OrderItemID, &item.OrderID, &item.ItemID,
			&item.Maker, &item.ItemName, &item.ItemNumber, &item.Unit,
			&item.Quantity, &item.UnitPrice, &item.ShippingFee, &receivedAt, &shippedAt, &item.ItemNotes, // ★&item.ShippingFee を追加
		)
		if err != nil {
			return nil, err
		}

		if receivedAt.Valid {
			item.ReceivedAt = &receivedAt.Time
		}
		if shippedAt.Valid {
			item.ShippedAt = &shippedAt.Time
		}

		o.Items = append(o.Items, item)
	}

	return &o, nil
}

func (r *purchaseOrderRepository) GetAllOrders() ([]model.PurchaseOrder, error) {
	query := `
		SELECT 
			po.order_id, po.order_date, po.supplier_id, COALESCE(s.supplier_name, ''),
			po.employee_id, COALESCE(e1.employee_name, ''), po.site_name,
			po.shipping_fee, po.status, COALESCE(po.notes, '')
		FROM purchase_orders po
		LEFT JOIN suppliers s ON po.supplier_id = s.supplier_id
		LEFT JOIN employees e1 ON po.employee_id = e1.employee_id
		ORDER BY po.order_id DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []model.PurchaseOrder
	for rows.Next() {
		var o model.PurchaseOrder
		err := rows.Scan(
			&o.OrderID, &o.OrderDate, &o.SupplierID, &o.SupplierName,
			&o.EmployeeID, &o.EmployeeName, &o.SiteName,
			&o.ShippingFee, &o.Status, &o.Notes,
		)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}

	return orders, nil
}

func (r *purchaseOrderRepository) UpdateOrderItemReceived(tx *sql.Tx, orderItemID int, receivedAt time.Time) error {
	query := `UPDATE purchase_order_items SET received_at = ?, updated_at = DATETIME('now', 'localtime') WHERE order_item_id = ?`
	_, err := tx.Exec(query, receivedAt, orderItemID)
	return err
}

func (r *purchaseOrderRepository) UpdateOrderStatus(tx *sql.Tx, orderID int, status string) error {
	query := `UPDATE purchase_orders SET status = ?, updated_at = DATETIME('now', 'localtime') WHERE order_id = ?`
	_, err := tx.Exec(query, status, orderID)
	return err
}
