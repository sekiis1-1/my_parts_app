package service

import (
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/utils"

	"github.com/cockroachdb/errors"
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
		return errors.New("従業員IDおよび従業員名は必須です")
	}
	if err := s.repo.UpsertEmployee(e); err != nil {
		return errors.Wrapf(err, "従業員保存エラー (EmployeeID: %s)", e.EmployeeID)
	}
	return nil
}

// GetAllEmployees は従業員マスタの全レコードを取得します
func (s *employeeService) GetAllEmployees() ([]model.Employee, error) {
	list, err := s.repo.GetAllEmployees()
	if err != nil {
		return nil, errors.Wrap(err, "従業員一覧取得エラー")
	}
	return list, nil
}
