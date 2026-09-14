package repository

import (
	"database/sql"
	"my_parts_app/internal/model"
)

// EmployeeRepository は従業員マスタのデータ操作を抽象化するインターフェースです
type EmployeeRepository interface {
	UpsertEmployee(employee *model.Employee) error
	GetAllEmployees() ([]model.Employee, error)
}

// employeeRepository は従業員マスタのデータ操作を実装する構造体です
type employeeRepository struct {
	db *sql.DB
}

// NewEmployeeRepository は新しい EmployeeRepository を作成します
func NewEmployeeRepository(db *sql.DB) EmployeeRepository {
	return &employeeRepository{db: db}
}

// UpsertEmployee は従業員マスタのレコードを挿入または更新します
func (r *employeeRepository) UpsertEmployee(e *model.Employee) error {
	query := `
	INSERT INTO employees (employee_id, employee_name)
	VALUES (?, ?)
	ON CONFLICT(employee_id) DO UPDATE SET
		employee_name = excluded.employee_name;
	`
	// クエリを実行して従業員マスタのレコードを挿入または更新
	_, err := r.db.Exec(query, e.EmployeeID, e.EmployeeName)
	return err
}

// GetAllEmployees は従業員マスタの全レコードを取得します
func (r *employeeRepository) GetAllEmployees() ([]model.Employee, error) {
	query := `SELECT employee_id, employee_name FROM employees ORDER BY employee_id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 全レコードを取得してリストに格納
	list := make([]model.Employee, 0)
	for rows.Next() {
		var e model.Employee
		if err := rows.Scan(&e.EmployeeID, &e.EmployeeName); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, nil
}
