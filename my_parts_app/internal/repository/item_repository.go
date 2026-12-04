package repository

import (
	"errors"
	"my_parts_app/internal/model"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ItemRepository interface {
	UpsertItem(item *model.Item) error
	GetAllItems() ([]model.Item, error)
	GetItemByID(id string) (*model.Item, error)
	GetItemByItemNumber(itemNumber string) (*model.Item, error)
	GetCountByPrefix(prefix string) (int, error)
	GetItemIDsByPrefix(prefix string) ([]string, error)
}

type itemRepository struct {
	db *gorm.DB
}

func NewItemRepository(db *gorm.DB) ItemRepository {
	return &itemRepository{db: db}
}

// WithTx は指定されたトランザクションをバインドしたリポジトリを返します
func (r *itemRepository) WithTx(tx *gorm.DB) ItemRepository {
	if tx == nil {
		return r
	}
	return &itemRepository{db: tx}
}

func (r *itemRepository) UpsertItem(item *model.Item) error {
	updatedAt := item.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = time.Now()
	}
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "item_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"small_category_id":        item.SmallCategoryID,
			"item_type":                item.ItemType,
			"maker":                    item.Maker,
			"item_name":                item.ItemName,
			"item_number":              item.ItemNumber,
			"notes":                    item.Notes,
			"unit":                     item.Unit,
			"selling_price":            item.SellingPrice,
			"selling_price_updated_at": item.SellingPriceUpdatedAt,
			"reorder_point":            item.ReorderPoint,
			"is_asset_managed":         item.IsAssetManaged,
			"updated_at":               updatedAt,
		}),
	}).Create(item).Error
}

func (r *itemRepository) GetAllItems() ([]model.Item, error) {
	var list []model.Item
	err := r.db.Table("items i").
		Select("i.*, sc.small_category_name AS small_category_name").
		Joins("LEFT JOIN small_categories sc ON i.small_category_id = sc.small_category_id").
		Order("i.item_id ASC").
		Scan(&list).Error
	return list, err
}

func (r *itemRepository) GetItemByID(id string) (*model.Item, error) {
	var i model.Item
	err := r.db.Table("items i").
		Select("i.*, sc.small_category_name AS small_category_name").
		Joins("LEFT JOIN small_categories sc ON i.small_category_id = sc.small_category_id").
		Where("i.item_id = ?", id).Take(&i).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (r *itemRepository) GetItemByItemNumber(itemNumber string) (*model.Item, error) {
	if itemNumber == "" {
		return nil, nil
	}

	var i model.Item
	err := r.db.Where("item_number = ?", itemNumber).Take(&i).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (r *itemRepository) GetCountByPrefix(prefix string) (int, error) {
	var count int64
	err := r.db.Model(&model.Item{}).Where("item_id LIKE ?", prefix+"%").Count(&count).Error
	return int(count), err
}

func (r *itemRepository) GetItemIDsByPrefix(prefix string) ([]string, error) {
	var ids []string
	err := r.db.Model(&model.Item{}).Where("item_id LIKE ?", prefix+"%").Pluck("item_id", &ids).Error
	return ids, err
}
