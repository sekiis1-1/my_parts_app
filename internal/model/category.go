package model

// Category は大分類マスタのデータ構造を表します
type Category struct {
	CategoryID   string `json:"category_id"`   // 大分類ID (例: CAT-01)
	CategoryName string `json:"category_name"` // 大分類名
}
