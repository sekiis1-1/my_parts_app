package model

// Supplier は仕入先マスタのデータ構造を表します
type Supplier struct {
	SupplierID    string `json:"supplier_id"`    // 仕入先ID (例: SUP-001)
	SupplierName  string `json:"supplier_name"`  // 会社名
	ContactPerson string `json:"contact_person"` // 担当者名
	Phone         string `json:"phone"`          // 電話番号
	Email         string `json:"email"`          // メールアドレス
	Notes         string `json:"notes"`          // 備考
}
