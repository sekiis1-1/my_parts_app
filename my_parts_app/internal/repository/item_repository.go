package repository

import (
	"database/sql"
	"my_parts_app/internal/model"
)

type ItemRepository struct {
	db *sql.DB
}

// NewItemRepository はリポジトリの構造体を初期化して返します（依存性の注入）
func NewItemRepository(db *sql.DB) *ItemRepository {
	return &ItemRepository{db: db}
}

// GetAll は全品目を取得します
func (r *ItemRepository) GetAll() ([]model.Item, error) {
	query := `SELECT item_id, small_category_id, item_name, item_number, maker, unit, selling_price, notes, reorder_point, is_asset_managed FROM items`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close() // 関数の終了時に必ずクローズ

	var items []model.Item
	for rows.Next() {
		var item model.Item
		// ScanでSQLの取得結果を構造体のフィールドにマッピング
		err := rows.Scan(
			&item.ItemID, &item.SmallCategoryID, &item.ItemName,
			&item.ItemNumber, &item.Maker, &item.Unit,
			&item.SellingPrice, &item.Notes, &item.ReorderPoint, &item.IsAssetManaged,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// Create は品目を新規登録します
func (r *ItemRepository) Create(item *model.Item) error {
	query := `
	INSERT INTO items (item_id, small_category_id, item_name, item_number, maker, unit, selling_price, notes, reorder_point, is_asset_managed)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(query,
		item.ItemID, item.SmallCategoryID, item.ItemName,
		item.ItemNumber, item.Maker, item.Unit,
		item.SellingPrice, item.Notes, item.ReorderPoint, item.IsAssetManaged,
	)
	return err
}

// GetCountBySmallCategory は指定された小分類IDに属する品目数を返します
func (r *ItemRepository) GetCountBySmallCategory(smallCategoryID string) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM items WHERE small_category_id = ?`
	// QueryRow は1行だけ取得する場合に使用し、Scan で値を受け取ります
	err := r.db.QueryRow(query, smallCategoryID).Scan(&count)
	return count, err
}
