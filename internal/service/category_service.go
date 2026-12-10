package service

import (
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/utils"

	"github.com/cockroachdb/errors"
	"gorm.io/gorm"
)

type CategoryService interface {
	UpsertCategory(category *model.Category) error
	GetAllCategories() ([]model.Category, error)

	// Phase 2 追加メソッド
	UpsertSubCategory(sub *model.SubCategory) error
	GetSubCategoriesByCategoryID(categoryID string) ([]model.SubCategory, error)
	GetAllSubCategories() ([]model.SubCategory, error)

	UpsertSmallCategory(small *model.SmallCategory) error
	GetSmallCategoriesBySubCategoryID(subCategoryID string) ([]model.SmallCategory, error)
	GetAllSmallCategories() ([]model.SmallCategory, error)
}

type categoryService struct {
	repo repository.CategoryRepository
}

func NewCategoryService(repo repository.CategoryRepository) CategoryService {
	return &categoryService{repo: repo}
}

// WithTx はトランザクションをバインドしたサービスを返します
func (s *categoryService) WithTx(tx *gorm.DB) CategoryService {
	if tx == nil {
		return s
	}
	if tc, ok := s.repo.(interface{ WithTx(*gorm.DB) repository.CategoryRepository }); ok {
		return &categoryService{repo: tc.WithTx(tx)}
	}
	return s
}

func (s *categoryService) UpsertCategory(c *model.Category) error {
	utils.TrimStrings(&c.CategoryID, &c.CategoryName)
	c.CategoryID = utils.NormalizeText(c.CategoryID)
	c.CategoryName = utils.NormalizeSymbols(c.CategoryName)
	if c.CategoryID == "" || c.CategoryName == "" {
		return errors.New("カテゴリIDおよびカテゴリ名は必須です")
	}
	if err := s.repo.UpsertCategory(c); err != nil {
		return errors.Wrapf(err, "カテゴリ保存エラー (CategoryID: %s)", c.CategoryID)
	}
	return nil
}

func (s *categoryService) GetAllCategories() ([]model.Category, error) {
	list, err := s.repo.GetAllCategories()
	if err != nil {
		return nil, errors.Wrap(err, "カテゴリ一覧取得エラー")
	}
	return list, nil
}

// --- 中分類 Service ---

func (s *categoryService) UpsertSubCategory(sub *model.SubCategory) error {
	utils.TrimStrings(&sub.SubCategoryID, &sub.CategoryID, &sub.SubCategoryName)
	sub.SubCategoryID = utils.NormalizeText(sub.SubCategoryID)
	sub.CategoryID = utils.NormalizeText(sub.CategoryID)
	sub.SubCategoryName = utils.NormalizeSymbols(sub.SubCategoryName)
	if sub.SubCategoryID == "" || sub.CategoryID == "" || sub.SubCategoryName == "" {
		return errors.New("中分類ID、親カテゴリID、および中分類名は必須です")
	}
	if err := s.repo.UpsertSubCategory(sub); err != nil {
		return errors.Wrapf(err, "中分類保存エラー (SubCategoryID: %s)", sub.SubCategoryID)
	}
	return nil
}

func (s *categoryService) GetSubCategoriesByCategoryID(categoryID string) ([]model.SubCategory, error) {
	if categoryID == "" {
		return nil, errors.New("category_id は必須です")
	}
	list, err := s.repo.GetSubCategoriesByCategoryID(categoryID)
	if err != nil {
		return nil, errors.Wrapf(err, "中分類一覧取得エラー (CategoryID: %s)", categoryID)
	}
	return list, nil
}

func (s *categoryService) GetAllSubCategories() ([]model.SubCategory, error) {
	list, err := s.repo.GetAllSubCategories()
	if err != nil {
		return nil, errors.Wrap(err, "全中分類一覧取得エラー")
	}
	return list, nil
}

// --- 小分類 Service ---

func (s *categoryService) UpsertSmallCategory(small *model.SmallCategory) error {
	utils.TrimStrings(&small.SmallCategoryID, &small.SubCategoryID, &small.SmallCategoryName, &small.Notes)
	small.SmallCategoryID = utils.NormalizeText(small.SmallCategoryID)
	small.SubCategoryID = utils.NormalizeText(small.SubCategoryID)
	small.SmallCategoryName = utils.NormalizeSymbols(small.SmallCategoryName)
	if small.SmallCategoryID == "" || small.SubCategoryID == "" || small.SmallCategoryName == "" {
		return errors.New("小分類ID、親中分類ID、および小分類名は必須です")
	}
	if err := s.repo.UpsertSmallCategory(small); err != nil {
		return errors.Wrapf(err, "小分類保存エラー (SmallCategoryID: %s)", small.SmallCategoryID)
	}
	return nil
}

func (s *categoryService) GetSmallCategoriesBySubCategoryID(subCategoryID string) ([]model.SmallCategory, error) {
	if subCategoryID == "" {
		return nil, errors.New("sub_category_id は必須です")
	}
	list, err := s.repo.GetSmallCategoriesBySubCategoryID(subCategoryID)
	if err != nil {
		return nil, errors.Wrapf(err, "小分類一覧取得エラー (SubCategoryID: %s)", subCategoryID)
	}
	return list, nil
}

func (s *categoryService) GetAllSmallCategories() ([]model.SmallCategory, error) {
	list, err := s.repo.GetAllSmallCategories()
	if err != nil {
		return nil, errors.Wrap(err, "全小分類一覧取得エラー")
	}
	return list, nil
}
