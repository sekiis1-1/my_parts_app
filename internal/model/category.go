package model

// Categoryマスタ
type Category struct {
	CategoryID   string `json:"category_id"`   // 大分類ID (例: CAT-01)
	CategoryName string `json:"category_name"` // 大分類名
}

// SubCategoryマスタ
type SubCategory struct {
	SubCategoryID   string `json:"sub_category_id"`   // 中分類ID (例: SUB-01)
	CategoryID      string `json:"category_id"`       // 大分類ID (例: CAT-01)
	SubCategoryName string `json:"sub_category_name"` // 中分類名
}

// SmallCategoryマスタ
type SmallCategory struct {
	SmallCategoryID   string `json:"small_category_id"`   // 小分類ID (例: SML-01)
	SubCategoryID     string `json:"sub_category_id"`     // 中分類ID (例: SUB-01)
	SmallCategoryName string `json:"small_category_name"` // 小分類名
	SortNum           int    `json:"sort_num"`            // 並び順
	Notes             string `json:"notes"`               // 備考
}
