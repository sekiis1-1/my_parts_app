package repository

// import (
// 	"errors"
// 	"fmt"
// 	"my_parts_app/internal/model"
// 	"time"

// 	"gorm.io/gorm"
// 	"gorm.io/gorm/clause"
// )

// type StockRepository interface {
// 	GetStocks(warehouseID, itemID string) ([]model.Stock, error)
// 	ProcessTransaction(tx *gorm.DB, tr *model.StockTransaction) error
// 	GetTransactions(warehouseID, itemID string) ([]model.StockTransaction, error)
// 	GetDB() *gorm.DB
// }

// type stockRepository struct {
// 	db *gorm.DB
// }

// func NewStockRepository(db *gorm.DB) StockRepository {
// 	return &stockRepository{db: db}
// }

// func (r *stockRepository) GetDB() *gorm.DB {
// 	return r.db
// }

// func (r *stockRepository) GetStocks(warehouseID, itemID string) ([]model.Stock, error) {
// 	var list []model.Stock
// 	query := r.db.Table("stocks s").
// 		Select("s.item_id, s.warehouse_id, s.current_stock, s.rack_location, i.item_name, w.warehouse_name").
// 		Joins("JOIN items i ON s.item_id = i.item_id").
// 		Joins("JOIN warehouses w ON s.warehouse_id = w.warehouse_id")

// 	if warehouseID != "" {
// 		query = query.Where("s.warehouse_id = ?", warehouseID)
// 	}
// 	if itemID != "" {
// 		query = query.Where("s.item_id = ?", itemID)
// 	}

// 	err := query.Order("s.item_id ASC, s.warehouse_id ASC").Scan(&list).Error
// 	return list, err
// }

// func (r *stockRepository) ProcessTransaction(tx *gorm.DB, tr *model.StockTransaction) error {
// 	dbTx := tx
// 	if dbTx == nil {
// 		dbTx = r.db
// 	}

// 	// 1. 現在在庫数を取得
// 	var currentStock int
// 	err := dbTx.Model(&model.Stock{}).
// 		Select("current_stock").
// 		Where("item_id = ? AND warehouse_id = ?", tr.ItemID, tr.WarehouseID).
// 		Scan(&currentStock).Error

// 	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
// 		return fmt.Errorf("在庫照会エラー: %w", err)
// 	}

// 	// 2. 変動量の計算
// 	var delta int
// 	switch tr.TransactionType {
// 	case "入庫":
// 		delta = tr.Quantity
// 	case "出庫":
// 		delta = -tr.Quantity
// 		if currentStock+delta < 0 {
// 			return fmt.Errorf("出庫数が現在在庫数(%d)を超えています", currentStock)
// 		}
// 	case "棚卸調整":
// 		delta = tr.Quantity - currentStock
// 	default:
// 		return fmt.Errorf("無効な区分です: %s", tr.TransactionType)
// 	}

// 	// 3. stocks テーブルの更新 (UPSERT)
// 	if tr.TransactionType == "棚卸調整" {
// 		err = dbTx.Clauses(clause.OnConflict{
// 			Columns:   []clause.Column{{Name: "item_id"}, {Name: "warehouse_id"}},
// 			DoUpdates: clause.AssignmentColumns([]string{"current_stock"}),
// 		}).Create(&model.Stock{
// 			ItemID:       tr.ItemID,
// 			WarehouseID:  tr.WarehouseID,
// 			CurrentStock: tr.Quantity,
// 		}).Error
// 	} else {
// 		err = dbTx.Clauses(clause.OnConflict{
// 			Columns: []clause.Column{{Name: "item_id"}, {Name: "warehouse_id"}},
// 			DoUpdates: clause.Assignments(map[string]interface{}{
// 				"current_stock": gorm.Expr("stocks.current_stock + ?", delta),
// 			}),
// 		}).Create(&model.Stock{
// 			ItemID:       tr.ItemID,
// 			WarehouseID:  tr.WarehouseID,
// 			CurrentStock: delta,
// 		}).Error
// 	}

// 	if err != nil {
// 		return fmt.Errorf("在庫更新エラー: %w", err)
// 	}

// 	// 4. stock_transactions 履歴の挿入
// 	if tr.TransactionDate.IsZero() {
// 		tr.TransactionDate = time.Now()
// 	}
// 	if err := dbTx.Create(tr).Error; err != nil {
// 		return fmt.Errorf("履歴作成エラー: %w", err)
// 	}

// 	return nil
// }

// func (r *stockRepository) GetTransactions(warehouseID, itemID string) ([]model.StockTransaction, error) {
// 	var list []model.StockTransaction
// 	query := r.db.Model(&model.StockTransaction{})

// 	if warehouseID != "" {
// 		query = query.Where("warehouse_id = ?", warehouseID)
// 	}
// 	if itemID != "" {
// 		query = query.Where("item_id = ?", itemID)
// 	}

// 	err := query.Order("transaction_date DESC, transaction_id DESC").Find(&list).Error
// 	return list, err
// }
