package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/utils"

	"gorm.io/gorm"
)

type EmployeeService interface {
	UpsertEmployee(employee *model.Employee) error
	GetAllEmployees() ([]model.Employee, error)
}

type employeeService struct {
	repo repository.EmployeeRepository
}

func NewEmployeeService(repo repository.EmployeeRepository) EmployeeService {
	return &employeeService{repo: repo}
}

// WithTx はトランザクションをバインドしたサービスを返します
func (s *employeeService) WithTx(tx *gorm.DB) EmployeeService {
	if tx == nil {
		return s
	}
	if tc, ok := s.repo.(interface{ WithTx(*gorm.DB) repository.EmployeeRepository }); ok {
		return &employeeService{repo: tc.WithTx(tx)}
	}
	return s
}

// UpsertEmployee は従業員マスタのレコードを挿入または更新します
func (s *employeeService) UpsertEmployee(e *model.Employee) error {
	utils.TrimStrings(&e.EmployeeID, &e.EmployeeName)
	e.EmployeeID = utils.NormalizeText(e.EmployeeID)
	e.EmployeeName = utils.NormalizeSymbols(e.EmployeeName)
	if e.EmployeeID == "" || e.EmployeeName == "" {
		return fmt.Errorf("従業員IDおよび従業員名は必須です")
	}
	return s.repo.UpsertEmployee(e)
}

// GetAllEmployees は従業員マスタの全レコードを取得します
func (s *employeeService) GetAllEmployees() ([]model.Employee, error) {
	return s.repo.GetAllEmployees()
}
