package repository

import (
	"my_parts_app/internal/model"
	"time"

	"github.com/cockroachdb/errors"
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
	if err := r.db.Clauses(clause.OnConflict{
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
	}).Create(item).Error; err != nil {
		return errors.Wrapf(err, "品目登録・更新エラー (ItemID: %s)", item.ItemID)
	}
	return nil
}

func (r *itemRepository) GetAllItems() ([]model.Item, error) {
	var list []model.Item
	if err := r.db.Table("items i").
		Select("i.*, sc.small_category_name AS small_category_name").
		Joins("LEFT JOIN small_categories sc ON i.small_category_id = sc.small_category_id").
		Order("i.item_id ASC").
		Scan(&list).Error; err != nil {
		return nil, errors.Wrap(err, "全品目取得エラー")
	}
	return list, nil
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
		return nil, errors.Wrapf(err, "品目取得エラー (ItemID: %s)", id)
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
		return nil, errors.Wrapf(err, "品目取得エラー (ItemNumber: %s)", itemNumber)
	}
	return &i, nil
}

func (r *itemRepository) GetCountByPrefix(prefix string) (int, error) {
	var count int64
	if err := r.db.Model(&model.Item{}).Where("item_id LIKE ?", prefix+"%").Count(&count).Error; err != nil {
		return 0, errors.Wrapf(err, "品目ID件数取得エラー (prefix: %s)", prefix)
	}
	return int(count), nil
}

func (r *itemRepository) GetItemIDsByPrefix(prefix string) ([]string, error) {
	var ids []string
	if err := r.db.Model(&model.Item{}).Where("item_id LIKE ?", prefix+"%").Pluck("item_id", &ids).Error; err != nil {
		return nil, errors.Wrapf(err, "品目ID一覧取得エラー (prefix: %s)", prefix)
	}
	return ids, nil
}
