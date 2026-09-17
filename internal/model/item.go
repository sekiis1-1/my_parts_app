package model

import "time"

type Item struct {
	ItemID                string     `json:"item_id"`
	SmallCategoryID       string     `json:"small_category_id"`
	ItemType              string     `json:"item_type"`
	Maker                 string     `json:"maker"`
	ItemName              string     `json:"item_name"`
	ItemNumber            string     `json:"item_number"`
	Notes                 string     `json:"notes"`
	Unit                  string     `json:"unit"`
	SellingPrice          float64    `json:"selling_price"`
	SellingPriceUpdatedAt *time.Time `json:"selling_price_updated_at,omitempty"`
	ReorderPoint          int        `json:"reorder_point"`
	IsAssetManaged        bool       `json:"is_asset_managed"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}
