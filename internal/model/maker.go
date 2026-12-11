package model

type Maker struct {
	MakerID   string `gorm:"primaryKey;column:maker_id" json:"maker_id"` // メーカーID
	MakerName string `gorm:"column:maker_name" json:"maker_name"`        // メーカー名
}
