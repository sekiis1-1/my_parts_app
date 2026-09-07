package service

import (
	"fmt"
	"time"

	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
)

type StockService struct {
	repo *repository.StockRepository
}

func NewStockService(repo *repository.StockRepository) *StockService {
	return &StockService{repo: repo}
}

func (s *StockService) GetStockList() ([]model.Stock, error) {
	return s.repo.GetAllStock()
}

func (s *StockService) ProcessTransaction(tx *model.StockTransaction) error {
	if tx.ItemID == "" || tx.WarehouseID == "" {
		return fmt.Errorf("品目IDと倉庫IDは必須項目です")
	}
	if tx.Quantity <= 0 {
		return fmt.Errorf("数量は1以上を指定してください")
	}

	// 自動採番・タイムスタンプ割り当て
	tx.TransactionID = fmt.Sprintf("TRX-%d", time.Now().UnixNano()%100000000)
	tx.TransactionDate = time.Now()

	// 区分に応じた変動量の計算 (+ / -)
	qtyChange := 0
	switch tx.TransactionType {
	case "入庫":
		qtyChange = tx.Quantity
	case "出庫":
		qtyChange = -tx.Quantity
	case "棚卸調整":
		qtyChange = tx.Quantity // 調整量の直接加減算
	default:
		return fmt.Errorf("無効な処理区分です (入庫 / 出庫 / 棚卸調整 を指定してください)")
	}

	return s.repo.RecordTransaction(tx, qtyChange)
}
