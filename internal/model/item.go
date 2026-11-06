package model

import "time"

type Item struct {
	ItemID                string     `gorm:"primaryKey;column:item_id" json:"item_id"`                                  // 品目ID
	SmallCategoryID       string     `gorm:"column:small_category_id" json:"small_category_id"`                         // 小分類ID
	ItemType              string     `gorm:"column:item_type" json:"item_type"`                                         // 品目タイプ
	Maker                 string     `gorm:"column:maker" json:"maker"`                                                 // メーカー
	ItemName              string     `gorm:"column:item_name" json:"item_name"`                                         // 品名
	ItemNumber            string     `gorm:"column:item_number" json:"item_number"`                                     // 型式 / メーカー品番
	Notes                 string     `gorm:"column:notes" json:"notes"`                                                 // 備考
	Unit                  string     `gorm:"column:unit" json:"unit"`                                                   // 数量単位
	SellingPrice          float64    `gorm:"column:selling_price" json:"selling_price"`                                 // 現在の売価
	SellingPriceUpdatedAt *time.Time `gorm:"column:selling_price_updated_at" json:"selling_price_updated_at,omitempty"` // 売価更新日時
	ReorderPoint          int        `gorm:"column:reorder_point" json:"reorder_point"`                                 // 発注点
	IsAssetManaged        bool       `gorm:"column:is_asset_managed" json:"is_asset_managed"`                           // 0:対象外, 1:個体管理対象
	CreatedAt             time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`                        // 作成日時
	UpdatedAt             time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`                        // 更新日時

	// ★ 追加: 小分類名 (JOIN取得用)
	SmallCategoryName string `gorm:"column:small_category_name;<-:false" json:"small_category_name,omitempty"`
}
