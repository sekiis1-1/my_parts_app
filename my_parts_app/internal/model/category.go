package model

type Category struct {
	CategoryID   string `gorm:"primaryKey;column:category_id" json:"category_id"` // 大分類ID (例: CAT-01)
	CategoryName string `gorm:"column:category_name" json:"category_name"`        // 大分類名
}

type SubCategory struct {
	SubCategoryID   string `gorm:"primaryKey;column:sub_category_id" json:"sub_category_id"` // 中分類ID (例: SUB-01)
	CategoryID      string `gorm:"column:category_id" json:"category_id"`                    // 大分類ID (例: CAT-01)
	SubCategoryName string `gorm:"column:sub_category_name" json:"sub_category_name"`        // 中分類名
}

type SmallCategory struct {
	SmallCategoryID   string `gorm:"primaryKey;column:small_category_id" json:"small_category_id"` // 小分類ID (例: SML-01)
	SubCategoryID     string `gorm:"column:sub_category_id" json:"sub_category_id"`                // 中分類ID (例: SUB-01)
	SmallCategoryName string `gorm:"column:small_category_name" json:"small_category_name"`        // 小分類名
	SortNum           int    `gorm:"column:sort_num" json:"sort_num"`                              // 並び順
	Notes             string `gorm:"column:notes" json:"notes"`                                    // 備考
}
