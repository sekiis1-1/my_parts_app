package model

// Employee は社員マスタのデータ構造を表します
type Employee struct {
	EmployeeID   string `gorm:"primaryKey;column:employee_id" json:"employee_id"` // 社員ID (例: EMP-001)
	EmployeeName string `gorm:"column:employee_name" json:"employee_name"`        // 社員名
}

// type ManagedAsset struct {
// AssetID      string `gorm:"primaryKey;column:asset_id" json:"asset_id"`      // 社員ID (例: AST-0001)
// ItemID       string `gorm:"column:item_id" json:"item_id"`                   // 品目ID
// ItemName     string `gorm:"-" json:"item_name,omitempty"`                    // 品目名
// SerialNumber string `gorm:"column:serial_number" json:"serial_number"`       // 品目シリアルNo
// Status       string `gorm:"column:status" json:"status"`                     // 状態 ("保管中", "貸与中")
// EmployeeID   string `gorm:"column:employee_id" json:"employee_id,omitempty"` // 社員ID (例: EMP-001)
// EmployeeName string `gorm:"-" json:"employee_name,omitempty"`                // 社員名
// }

// type AssignAssetRequest struct {
// AssetID    string `json:"asset_id"`
// EmployeeID string `json:"employee_id"`
// }

// type ReturnAssetRequest struct {
// AssetID string `json:"asset_id"`
// }
