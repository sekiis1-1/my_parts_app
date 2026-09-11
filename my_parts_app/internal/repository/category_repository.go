package repository

import (
	"database/sql"
	"my_parts_app/internal/model"
)

// CategoryRepository は大分類マスタのデータ操作を抽象化するインターフェースです
type CategoryRepository interface {
	UpsertCategory(category *model.Category) error
	GetAllCategories() ([]model.Category, error)
}

// categoryRepository は大分類マスタのデータ操作を実装する構造体です
type categoryRepository struct {
	db *sql.DB
}

// NewCategoryRepository は新しい CategoryRepository を作成します
func NewCategoryRepository(db *sql.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

// UpsertCategory は大分類マスタのレコードを挿入または更新します
func (r *categoryRepository) UpsertCategory(c *model.Category) error {
	query := `
	INSERT INTO categories (category_id, category_name)
	VALUES (?, ?)
	ON CONFLICT(category_id) DO UPDATE SET
		category_name = excluded.category_name;
	`
	_, err := r.db.Exec(query, c.CategoryID, c.CategoryName)
	return err
}

// GetAllCategories は大分類マスタの全レコードを取得します
func (r *categoryRepository) GetAllCategories() ([]model.Category, error) {
	query := `SELECT category_id, category_name FROM categories ORDER BY category_id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Category
	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.CategoryID, &c.CategoryName); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}
