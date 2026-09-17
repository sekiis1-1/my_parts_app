package repository

import (
	"database/sql"
	"my_parts_app/internal/model"
)

type ItemRepository interface {
	UpsertItem(item *model.Item) error
	GetAllItems() ([]model.Item, error)
	GetItemByID(id string) (*model.Item, error)
	GetItemByItemNumber(itemNumber string) (*model.Item, error)
	GetCountByPrefix(prefix string) (int, error)
}

type itemRepository struct {
	db *sql.DB
}

func NewItemRepository(db *sql.DB) ItemRepository {
	return &itemRepository{db: db}
}

func (r *itemRepository) UpsertItem(item *model.Item) error {
	query := `
	INSERT INTO items (
		item_id, small_category_id, item_type, maker, item_name, item_number,
		notes, unit, selling_price, selling_price_updated_at, reorder_point, is_asset_managed,created_at, updated_at
	)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	ON CONFLICT(item_id) DO UPDATE SET
		small_category_id = excluded.small_category_id,
		item_type = excluded.item_type,
		maker = excluded.maker,
		item_name = excluded.item_name,
		item_number = excluded.item_number,
		notes = excluded.notes,
		unit = excluded.unit,
		selling_price = excluded.selling_price,
		selling_price_updated_at = excluded.selling_price_updated_at,
		reorder_point = excluded.reorder_point,
		is_asset_managed = excluded.is_asset_managed,
		updated_at = CURRENT_TIMESTAMP;
	`
	_, err := r.db.Exec(query,
		item.ItemID,
		item.SmallCategoryID,
		item.ItemType,
		item.Maker,
		item.ItemName,
		item.ItemNumber,
		item.Notes,
		item.Unit,
		item.SellingPrice,
		item.SellingPriceUpdatedAt,
		item.ReorderPoint,
		item.IsAssetManaged,
	)
	return err
}

func (r *itemRepository) GetAllItems() ([]model.Item, error) {
	query := `
	SELECT
		item_id, small_category_id, COALESCE(item_type, ''), COALESCE(maker, ''), item_name,
		COALESCE(item_number, ''), COALESCE(notes, ''), unit, selling_price,
		selling_price_updated_at, reorder_point, is_asset_managed,
		created_at, updated_at
	FROM items
	ORDER BY item_id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.Item, 0)
	for rows.Next() {
		var i model.Item
		var spUpdatedAt sql.NullTime
		if err := rows.Scan(
			&i.ItemID, &i.SmallCategoryID, &i.ItemType, &i.Maker, &i.ItemName,
			&i.ItemNumber, &i.Notes, &i.Unit, &i.SellingPrice,
			&spUpdatedAt, &i.ReorderPoint, &i.IsAssetManaged,
			&i.CreatedAt, &i.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if spUpdatedAt.Valid {
			i.SellingPriceUpdatedAt = &spUpdatedAt.Time
		}
		list = append(list, i)
	}
	return list, nil
}

func (r *itemRepository) GetItemByID(id string) (*model.Item, error) {
	query := `
	SELECT
		item_id, small_category_id, COALESCE(item_type, ''), COALESCE(maker, ''), item_name,
		COALESCE(item_number, ''), COALESCE(notes, ''), unit, selling_price,
		selling_price_updated_at, reorder_point, is_asset_managed,
		created_at, updated_at
	FROM items
	WHERE item_id = ?`
	row := r.db.QueryRow(query, id)

	var i model.Item
	var spUpdatedAt sql.NullTime
	err := row.Scan(
		&i.ItemID, &i.SmallCategoryID, &i.ItemType, &i.Maker, &i.ItemName,
		&i.ItemNumber, &i.Notes, &i.Unit, &i.SellingPrice,
		&spUpdatedAt, &i.ReorderPoint, &i.IsAssetManaged,
		&i.CreatedAt, &i.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if spUpdatedAt.Valid {
		i.SellingPriceUpdatedAt = &spUpdatedAt.Time
	}
	return &i, nil
}

// GetItemByItemNumber 型式(item_number)から品目レコードを取得
func (r *itemRepository) GetItemByItemNumber(itemNumber string) (*model.Item, error) {
	if itemNumber == "" {
		return nil, nil
	}

	query := `
	SELECT
		item_id, small_category_id, COALESCE(item_type, ''), COALESCE(maker, ''), item_name,
		COALESCE(item_number, ''), COALESCE(notes, ''), unit, selling_price,
		selling_price_updated_at, reorder_point, is_asset_managed,
		created_at, updated_at
	FROM items
	WHERE item_number = ?
	LIMIT 1`

	row := r.db.QueryRow(query, itemNumber)

	var i model.Item
	var spUpdatedAt sql.NullTime
	err := row.Scan(
		&i.ItemID, &i.SmallCategoryID, &i.ItemType, &i.Maker, &i.ItemName,
		&i.ItemNumber, &i.Notes, &i.Unit, &i.SellingPrice,
		&spUpdatedAt, &i.ReorderPoint, &i.IsAssetManaged,
		&i.CreatedAt, &i.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if spUpdatedAt.Valid {
		i.SellingPriceUpdatedAt = &spUpdatedAt.Time
	}
	return &i, nil
}

func (r *itemRepository) GetCountByPrefix(prefix string) (int, error) {
	query := `SELECT COUNT(*) FROM items WHERE item_id LIKE ?`
	var count int
	err := r.db.QueryRow(query, prefix+"%").Scan(&count)
	return count, err
}
