package model

// Employee は社員マスタのデータ構造を表します
type Employee struct {
	EmployeeID   string `json:"employee_id"`   // 社員ID (例: EMP-001)
	EmployeeName string `json:"employee_name"` // 社員名
}
