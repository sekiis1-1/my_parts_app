package repository

import (
	"database/sql"
	"fmt"
	"my_parts_app/internal/model"
)

type StockRepository struct {
	db *sql.DB
}

func NewStockRepository(db *sql.DB) *StockRepository {
	return &StockRepository{db: db}
}

// GetAllStock は全拠点の在庫一覧を取得します
func (r *StockRepository) GetAllStock() ([]model.Stock, error) {
	query := `SELECT item_id, warehouse_id, current_stock, rack_location FROM stock`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stocks []model.Stock
	for rows.Next() {
		var s model.Stock
		if err := rows.Scan(&s.ItemID, &s.WarehouseID, &s.CurrentStock, &s.RackLocation); err != nil {
			return nil, err
		}
		stocks = append(stocks, s)
	}
	return stocks, nil
}

// RecordTransaction は入出庫履歴の保存と現在庫数の更新を同一トランザクションで行います
func (r *StockRepository) RecordTransaction(tx *model.StockTransaction, qtyChange int) error {
	// 1. トランザクションの開始
	dbTx, err := r.db.Begin()
	if err != nil {
		return err
	}
	// エラー発生時は自動ロールバック（処理取り消し）するように設定
	defer dbTx.Rollback()

	// 2. 入出庫履歴レコードの追加
	trxQuery := `
	INSERT INTO stock_transactions (transaction_id, item_id, warehouse_id, transaction_type, quantity, actual_unit_price, transaction_date, employee_id)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err = dbTx.Exec(trxQuery,
		tx.TransactionID, tx.ItemID, tx.WarehouseID, tx.TransactionType,
		tx.Quantity, tx.ActualUnitPrice, tx.TransactionDate, tx.EmployeeID,
	)
	if err != nil {
		return fmt.Errorf("履歴記録エラー: %w", err)
	}

	// 3. 在庫数テーブルの更新（存在しない場合は新規作成：UPSERT構文）
	stockQuery := `
	INSERT INTO stock (item_id, warehouse_id, current_stock, rack_location)
	VALUES (?, ?, ?, '')
	ON CONFLICT(item_id, warehouse_id) DO UPDATE SET
		current_stock = current_stock + ?
	`
	_, err = dbTx.Exec(stockQuery, tx.ItemID, tx.WarehouseID, qtyChange, qtyChange)
	if err != nil {
		return fmt.Errorf("在庫数更新エラー: %w", err)
	}

	// 4. すべて成功したらコミット（確定）
	return dbTx.Commit()
}
