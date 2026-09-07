package model

import "time"

// Item は品目マスタのデータ構造を表します
type Item struct {
	ItemID                string    `json:"item_id"`                  // 品目コード (例: ITM-RLY-00001)
	SmallCategoryID       string    `json:"small_category_id"`        // 小分類ID
	ItemName              string    `json:"item_name"`                // 品名
	ItemNumber            string    `json:"item_number"`              // 型式 / メーカー品番
	Maker                 string    `json:"maker"`                    // メーカー
	Unit                  string    `json:"unit"`                     // 数量単位 (個, 缶, m等)
	SellingPrice          float64   `json:"selling_price"`            // 現在の売価
	SellingPriceUpdatedAt time.Time `json:"selling_price_updated_at"` // 売価更新日
	Notes                 string    `json:"notes"`                    // 補足
	ReorderPoint          int       `json:"reorder_point"`            // 発注点
	IsAssetManaged        bool      `json:"is_asset_managed"`         // 個体管理フラグ
}
