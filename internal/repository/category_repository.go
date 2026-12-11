package repository

import (
	"my_parts_app/internal/model"

	"github.com/cockroachdb/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CategoryRepository interface {
	UpsertCategory(category *model.Category) error
	GetAllCategories() ([]model.Category, error)

	UpsertSubCategory(sub *model.SubCategory) error
	GetSubCategoriesByCategoryID(categoryID string) ([]model.SubCategory, error)
	GetAllSubCategories() ([]model.SubCategory, error)

	UpsertSmallCategory(small *model.SmallCategory) error
	GetSmallCategoriesBySubCategoryID(subCategoryID string) ([]model.SmallCategory, error)
	GetAllSmallCategories() ([]model.SmallCategory, error)
}

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

// WithTx は指定されたトランザクションをバインドしたリポジトリを返します
func (r *categoryRepository) WithTx(tx *gorm.DB) CategoryRepository {
	if tx == nil {
		return r
	}
	return &categoryRepository{db: tx}
}

func (r *categoryRepository) UpsertCategory(c *model.Category) error {
	if err := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "category_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"category_name"}),
	}).Create(c).Error; err != nil {
		return errors.Wrapf(err, "カテゴリ登録・更新エラー (CategoryID: %s)", c.CategoryID)
	}
	return nil
}

func (r *categoryRepository) GetAllCategories() ([]model.Category, error) {
	var list []model.Category
	if err := r.db.Order("category_id ASC").Find(&list).Error; err != nil {
		return nil, errors.Wrap(err, "全カテゴリ取得エラー")
	}
	return list, nil
}

func (r *categoryRepository) UpsertSubCategory(sub *model.SubCategory) error {
	if err := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "sub_category_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"category_id", "sub_category_name"}),
	}).Create(sub).Error; err != nil {
		return errors.Wrapf(err, "中分類登録・更新エラー (SubCategoryID: %s)", sub.SubCategoryID)
	}
	return nil
}

func (r *categoryRepository) GetSubCategoriesByCategoryID(categoryID string) ([]model.SubCategory, error) {
	var list []model.SubCategory
	if err := r.db.Where("category_id = ?", categoryID).Order("sub_category_id ASC").Find(&list).Error; err != nil {
		return nil, errors.Wrapf(err, "中分類取得エラー (CategoryID: %s)", categoryID)
	}
	return list, nil
}

func (r *categoryRepository) GetAllSubCategories() ([]model.SubCategory, error) {
	var list []model.SubCategory
	if err := r.db.Order("sub_category_id ASC").Find(&list).Error; err != nil {
		return nil, errors.Wrap(err, "全中分類取得エラー")
	}
	return list, nil
}

func (r *categoryRepository) UpsertSmallCategory(small *model.SmallCategory) error {
	if err := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "small_category_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"sub_category_id", "small_category_name", "sort_num", "notes"}),
	}).Create(small).Error; err != nil {
		return errors.Wrapf(err, "小分類登録・更新エラー (SmallCategoryID: %s)", small.SmallCategoryID)
	}
	return nil
}

func (r *categoryRepository) GetSmallCategoriesBySubCategoryID(subCategoryID string) ([]model.SmallCategory, error) {
	var list []model.SmallCategory
	if err := r.db.Where("sub_category_id = ?", subCategoryID).
		Order("sort_num ASC, small_category_id ASC").
		Find(&list).Error; err != nil {
		return nil, errors.Wrapf(err, "小分類取得エラー (SubCategoryID: %s)", subCategoryID)
	}
	return list, nil
}

func (r *categoryRepository) GetAllSmallCategories() ([]model.SmallCategory, error) {
	var list []model.SmallCategory
	if err := r.db.Order("sort_num ASC, small_category_id ASC").Find(&list).Error; err != nil {
		return nil, errors.Wrap(err, "全小分類取得エラー")
	}
	return list, nil
}
