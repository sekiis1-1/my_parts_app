package repository

import (
	"database/sql"
	"my_parts_app/internal/model"
)

type CategoryRepository interface {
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

type categoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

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

func (r *categoryRepository) GetAllCategories() ([]model.Category, error) {
	query := `SELECT category_id, category_name FROM categories ORDER BY category_id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.Category, 0)
	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.CategoryID, &c.CategoryName); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

// --- 中分類 Repository ---

func (r *categoryRepository) UpsertSubCategory(sub *model.SubCategory) error {
	query := `
	INSERT INTO sub_categories (sub_category_id, category_id, sub_category_name)
	VALUES (?, ?, ?)
	ON CONFLICT(sub_category_id) DO UPDATE SET
		category_id = excluded.category_id,
		sub_category_name = excluded.sub_category_name;
	`
	_, err := r.db.Exec(query, sub.SubCategoryID, sub.CategoryID, sub.SubCategoryName)
	return err
}

func (r *categoryRepository) GetSubCategoriesByCategoryID(categoryID string) ([]model.SubCategory, error) {
	query := `SELECT sub_category_id, category_id, sub_category_name FROM sub_categories WHERE category_id = ? ORDER BY sub_category_id`
	rows, err := r.db.Query(query, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.SubCategory, 0)
	for rows.Next() {
		var sub model.SubCategory
		if err := rows.Scan(&sub.SubCategoryID, &sub.CategoryID, &sub.SubCategoryName); err != nil {
			return nil, err
		}
		list = append(list, sub)
	}
	return list, nil
}

// GetAllSubCategories 中分類の全件取得 (CSVエクスポート用)
func (r *categoryRepository) GetAllSubCategories() ([]model.SubCategory, error) {
	query := `SELECT sub_category_id, category_id, sub_category_name FROM sub_categories ORDER BY sub_category_id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.SubCategory, 0)
	for rows.Next() {
		var sub model.SubCategory
		if err := rows.Scan(&sub.SubCategoryID, &sub.CategoryID, &sub.SubCategoryName); err != nil {
			return nil, err
		}
		list = append(list, sub)
	}
	return list, nil
}

// --- 小分類 Repository ---

func (r *categoryRepository) UpsertSmallCategory(small *model.SmallCategory) error {
	query := `
	INSERT INTO small_categories (small_category_id, sub_category_id, small_category_name, sort_num, notes)
	VALUES (?, ?, ?, ?, ?)
	ON CONFLICT(small_category_id) DO UPDATE SET
		sub_category_id = excluded.sub_category_id,
		small_category_name = excluded.small_category_name,
		sort_num = excluded.sort_num,
		notes = excluded.notes;
	`
	_, err := r.db.Exec(query, small.SmallCategoryID, small.SubCategoryID, small.SmallCategoryName, small.SortNum, small.Notes)
	return err
}

func (r *categoryRepository) GetSmallCategoriesBySubCategoryID(subCategoryID string) ([]model.SmallCategory, error) {
	query := `SELECT small_category_id, sub_category_id, small_category_name, sort_num, COALESCE(notes, '') FROM small_categories WHERE sub_category_id = ? ORDER BY sort_num, small_category_id`
	rows, err := r.db.Query(query, subCategoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.SmallCategory, 0)
	for rows.Next() {
		var small model.SmallCategory
		if err := rows.Scan(&small.SmallCategoryID, &small.SubCategoryID, &small.SmallCategoryName, &small.SortNum, &small.Notes); err != nil {
			return nil, err
		}
		list = append(list, small)
	}
	return list, nil
}

// GetAllSmallCategories 小分類の全件取得 (CSVエクスポート用)
func (r *categoryRepository) GetAllSmallCategories() ([]model.SmallCategory, error) {
	query := `SELECT small_category_id, sub_category_id, small_category_name, sort_num, COALESCE(notes, '') FROM small_categories ORDER BY sort_num, small_category_id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.SmallCategory, 0)
	for rows.Next() {
		var small model.SmallCategory
		if err := rows.Scan(&small.SmallCategoryID, &small.SubCategoryID, &small.SmallCategoryName, &small.SortNum, &small.Notes); err != nil {
			return nil, err
		}
		list = append(list, small)
	}
	return list, nil
}
