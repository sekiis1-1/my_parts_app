package model

// Employee は社員マスタのデータ構造を表します
type Employee struct {
	EmployeeID   string `json:"employee_id"`   // 社員ID (例: EMP-001)
	EmployeeName string `json:"employee_name"` // 社員名
}

type ManagedAsset struct {
	AssetID      string `json:"asset_id"`
	ItemID       string `json:"item_id"`
	ItemName     string `json:"item_name,omitempty"`
	SerialNumber string `json:"serial_number"`
	Status       string `json:"status"` // "保管中", "貸与中"
	EmployeeID   string `json:"employee_id,omitempty"`
	EmployeeName string `json:"employee_name,omitempty"`
}

type AssignAssetRequest struct {
	AssetID    string `json:"asset_id"`
	EmployeeID string `json:"employee_id"`
}

type ReturnAssetRequest struct {
	AssetID string `json:"asset_id"`
}
