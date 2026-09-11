package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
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

// UpsertEmployee は従業員マスタのレコードを挿入または更新します
func (s *employeeService) UpsertEmployee(e *model.Employee) error {
	if e.EmployeeID == "" || e.EmployeeName == "" {
		return fmt.Errorf("従業員IDおよび従業員名は必須です")
	}
	return s.repo.UpsertEmployee(e)
}

// GetAllEmployees は従業員マスタの全レコードを取得します
func (s *employeeService) GetAllEmployees() ([]model.Employee, error) {
	return s.repo.GetAllEmployees()
}
