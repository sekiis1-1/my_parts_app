package repository

import (
	"database/sql"
	"fmt"
	"my_parts_app/internal/model"
)

type StockRepository interface {
	GetStocks(warehouseID, itemID string) ([]model.Stock, error)
	ProcessTransaction(tx *sql.Tx, tr *model.StockTransaction) error
	GetTransactions(warehouseID, itemID string) ([]model.StockTransaction, error)
	GetDB() *sql.DB
}

type stockRepository struct {
	db *sql.DB
}

func NewStockRepository(db *sql.DB) StockRepository {
	return &stockRepository{db: db}
}

func (r *stockRepository) GetDB() *sql.DB {
	return r.db
}

func (r *stockRepository) GetStocks(warehouseID, itemID string) ([]model.Stock, error) {
	query := `
	SELECT s.item_id, s.warehouse_id, s.current_stock, COALESCE(s.rack_location, ''), i.item_name, w.warehouse_name
	FROM stocks s
	JOIN items i ON s.item_id = i.item_id
	JOIN warehouses w ON s.warehouse_id = w.warehouse_id
	WHERE 1=1`

	args := make([]interface{}, 0)
	if warehouseID != "" {
		query += " AND s.warehouse_id = ?"
		args = append(args, warehouseID)
	}
	if itemID != "" {
		query += " AND s.item_id = ?"
		args = append(args, itemID)
	}
	query += " ORDER BY s.item_id, s.warehouse_id"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.Stock, 0)
	for rows.Next() {
		var s model.Stock
		if err := rows.Scan(&s.ItemID, &s.WarehouseID, &s.CurrentStock, &s.RackLocation, &s.ItemName, &s.WarehouseName); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func (r *stockRepository) ProcessTransaction(tx *sql.Tx, tr *model.StockTransaction) error {
	// 1. 現在在庫数を取得
	var currentStock int
	queryStock := `SELECT current_stock FROM stocks WHERE item_id = ? AND warehouse_id = ?`
	err := tx.QueryRow(queryStock, tr.ItemID, tr.WarehouseID).Scan(&currentStock)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("在庫照会エラー: %w", err)
	}

	// 2. 変動量の計算
	var delta int
	switch tr.TransactionType {
	case "入庫":
		delta = tr.Quantity
	case "出庫":
		delta = -tr.Quantity
		if currentStock+delta < 0 {
			return fmt.Errorf("出庫数が現在在庫数(%d)を超えています", currentStock)
		}
	case "棚卸調整":
		delta = tr.Quantity - currentStock
	default:
		return fmt.Errorf("無効な区分です: %s", tr.TransactionType)
	}

	// 3. stocks テーブルの更新 (UPSERT)
	if tr.TransactionType == "棚卸調整" {
		upsertQuery := `
		INSERT INTO stocks (item_id, warehouse_id, current_stock)
		VALUES (?, ?, ?)
		ON CONFLICT(item_id, warehouse_id) DO UPDATE SET
			current_stock = excluded.current_stock;`
		_, err = tx.Exec(upsertQuery, tr.ItemID, tr.WarehouseID, tr.Quantity)
	} else {
		upsertQuery := `
		INSERT INTO stocks (item_id, warehouse_id, current_stock)
		VALUES (?, ?, ?)
		ON CONFLICT(item_id, warehouse_id) DO UPDATE SET
			current_stock = current_stock + excluded.current_stock;`
		_, err = tx.Exec(upsertQuery, tr.ItemID, tr.WarehouseID, delta)
	}
	if err != nil {
		return fmt.Errorf("在庫更新エラー: %w", err)
	}

	// 4. stock_transactions 履歴の挿入
	insertTxQuery := `
	INSERT INTO stock_transactions (item_id, warehouse_id, transaction_type, quantity, actual_unit_price, employee_id, transaction_date)
	VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP);`
	_, err = tx.Exec(insertTxQuery, tr.ItemID, tr.WarehouseID, tr.TransactionType, tr.Quantity, tr.ActualUnitPrice, tr.EmployeeID)
	if err != nil {
		return fmt.Errorf("履歴作成エラー: %w", err)
	}

	return nil
}

func (r *stockRepository) GetTransactions(warehouseID, itemID string) ([]model.StockTransaction, error) {
	query := `
	SELECT transaction_id, item_id, warehouse_id, transaction_type, quantity, actual_unit_price, transaction_date, COALESCE(employee_id, '')
	FROM stock_transactions
	WHERE 1=1`
	args := make([]interface{}, 0)

	if warehouseID != "" {
		query += " AND warehouse_id = ?"
		args = append(args, warehouseID)
	}
	if itemID != "" {
		query += " AND item_id = ?"
		args = append(args, itemID)
	}
	query += " ORDER BY transaction_date DESC, transaction_id DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.StockTransaction, 0)
	for rows.Next() {
		var tr model.StockTransaction
		if err := rows.Scan(&tr.TransactionID, &tr.ItemID, &tr.WarehouseID, &tr.TransactionType, &tr.Quantity, &tr.ActualUnitPrice, &tr.TransactionDate, &tr.EmployeeID); err != nil {
			return nil, err
		}
		list = append(list, tr)
	}
	return list, nil
}
