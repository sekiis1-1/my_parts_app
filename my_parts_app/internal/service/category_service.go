package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
)

// CategoryService は大分類マスタのビジネスロジックを抽象化するインターフェースです
type CategoryService interface {
	UpsertCategory(category *model.Category) error
	GetAllCategories() ([]model.Category, error)
}

// categoryService は大分類マスタのビジネスロジックを実装する構造体です
type categoryService struct {
	repo repository.CategoryRepository
}

// NewCategoryService は新しい CategoryService を作成します
func NewCategoryService(repo repository.CategoryRepository) CategoryService {
	return &categoryService{repo: repo}
}

// UpsertCategory は大分類マスタのレコードを挿入または更新します
func (s *categoryService) UpsertCategory(c *model.Category) error {
	if c.CategoryID == "" || c.CategoryName == "" {
		return fmt.Errorf("カテゴリIDおよびカテゴリ名は必須です")
	}
	return s.repo.UpsertCategory(c)
}

// GetAllCategories は大分類マスタの全レコードを取得します
func (s *categoryService) GetAllCategories() ([]model.Category, error) {
	return s.repo.GetAllCategories()
}
