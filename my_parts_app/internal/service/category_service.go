package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/utils"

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
		return fmt.Errorf("カテゴリIDおよびカテゴリ名は必須です")
	}
	return s.repo.UpsertCategory(c)
}

func (s *categoryService) GetAllCategories() ([]model.Category, error) {
	return s.repo.GetAllCategories()
}

// --- 中分類 Service ---

func (s *categoryService) UpsertSubCategory(sub *model.SubCategory) error {
	utils.TrimStrings(&sub.SubCategoryID, &sub.CategoryID, &sub.SubCategoryName)
	sub.SubCategoryID = utils.NormalizeText(sub.SubCategoryID)
	sub.CategoryID = utils.NormalizeText(sub.CategoryID)
	sub.SubCategoryName = utils.NormalizeSymbols(sub.SubCategoryName)
	if sub.SubCategoryID == "" || sub.CategoryID == "" || sub.SubCategoryName == "" {
		return fmt.Errorf("中分類ID、親カテゴリID、および中分類名は必須です")
	}
	return s.repo.UpsertSubCategory(sub)
}

func (s *categoryService) GetSubCategoriesByCategoryID(categoryID string) ([]model.SubCategory, error) {
	if categoryID == "" {
		return nil, fmt.Errorf("category_id は必須です")
	}
	return s.repo.GetSubCategoriesByCategoryID(categoryID)
}

func (s *categoryService) GetAllSubCategories() ([]model.SubCategory, error) {
	return s.repo.GetAllSubCategories()
}

// --- 小分類 Service ---

func (s *categoryService) UpsertSmallCategory(small *model.SmallCategory) error {
	utils.TrimStrings(&small.SmallCategoryID, &small.SubCategoryID, &small.SmallCategoryName, &small.Notes)
	small.SmallCategoryID = utils.NormalizeText(small.SmallCategoryID)
	small.SubCategoryID = utils.NormalizeText(small.SubCategoryID)
	small.SmallCategoryName = utils.NormalizeSymbols(small.SmallCategoryName)
	if small.SmallCategoryID == "" || small.SubCategoryID == "" || small.SmallCategoryName == "" {
		return fmt.Errorf("小分類ID、親中分類ID、および小分類名は必須です")
	}
	return s.repo.UpsertSmallCategory(small)
}

func (s *categoryService) GetSmallCategoriesBySubCategoryID(subCategoryID string) ([]model.SmallCategory, error) {
	if subCategoryID == "" {
		return nil, fmt.Errorf("sub_category_id は必須です")
	}
	return s.repo.GetSmallCategoriesBySubCategoryID(subCategoryID)
}

func (s *categoryService) GetAllSmallCategories() ([]model.SmallCategory, error) {
	return s.repo.GetAllSmallCategories()
}
