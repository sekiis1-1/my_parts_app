package service

// import (
// 	"fmt"
// 	"my_parts_app/internal/model"
// 	"my_parts_app/internal/repository"
// )

// type StockService interface {
// 	GetStocks(warehouseID, itemID string) ([]model.Stock, error)
// 	ExecuteTransaction(tr *model.StockTransaction) error
// 	GetTransactions(warehouseID, itemID string) ([]model.StockTransaction, error)
// }

// type stockService struct {
// 	repo repository.StockRepository
// }

// func NewStockService(repo repository.StockRepository) StockService {
// 	return &stockService{repo: repo}
// }

// func (s *stockService) GetStocks(warehouseID, itemID string) ([]model.Stock, error) {
// 	return s.repo.GetStocks(warehouseID, itemID)
// }

// func (s *stockService) ExecuteTransaction(tr *model.StockTransaction) error {
// 	if tr.ItemID == "" || tr.WarehouseID == "" {
// 		return fmt.Errorf("品目IDおよび倉庫IDは必須です")
// 	}
// 	if tr.Quantity <= 0 && tr.TransactionType != "棚卸調整" {
// 		return fmt.Errorf("数量は1以上の数値を指定してください")
// 	}
// 	if tr.TransactionType != "入庫" && tr.TransactionType != "出庫" && tr.TransactionType != "棚卸調整" {
// 		return fmt.Errorf("区分は『入庫』『出庫』『棚卸調整』のいずれかを指定してください")
// 	}

// 	// トランザクション処理 (原子性の確保)
// 	tx := s.repo.GetDB().Begin()
// 	if tx.Error != nil {
// 		return fmt.Errorf("DBトランザクション開始失敗: %w", tx.Error)
// 	}
// 	defer tx.Rollback()

// 	if err := s.repo.ProcessTransaction(tx, tr); err != nil {
// 		return err
// 	}

// 	return tx.Commit().Error
// }

// func (s *stockService) GetTransactions(warehouseID, itemID string) ([]model.StockTransaction, error) {
// 	return s.repo.GetTransactions(warehouseID, itemID)
// }
