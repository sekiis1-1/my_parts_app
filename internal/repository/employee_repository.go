package repository

import (
	"my_parts_app/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type EmployeeRepository interface {
	UpsertEmployee(employee *model.Employee) error
	GetAllEmployees() ([]model.Employee, error)
}

type employeeRepository struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) EmployeeRepository {
	return &employeeRepository{db: db}
}

// WithTx は指定されたトランザクションをバインドしたリポジトリを返します
func (r *employeeRepository) WithTx(tx *gorm.DB) EmployeeRepository {
	if tx == nil {
		return r
	}
	return &employeeRepository{db: tx}
}

func (r *employeeRepository) UpsertEmployee(e *model.Employee) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "employee_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"employee_name"}),
	}).Create(e).Error
}

func (r *employeeRepository) GetAllEmployees() ([]model.Employee, error) {
	var list []model.Employee
	err := r.db.Order("employee_id ASC").Find(&list).Error
	return list, err
}
