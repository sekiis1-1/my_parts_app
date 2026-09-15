package repository

import (
	"database/sql"
	"fmt"
	"my_parts_app/internal/model"
)

type AssetRepository interface {
	GetAssets(status string) ([]model.ManagedAsset, error)
	GetAssetsByEmployee(employeeID string) ([]model.ManagedAsset, error)
	GetAssetByID(assetID string) (*model.ManagedAsset, error)
	GetNextAssetID() (string, error)
	CreateAsset(asset *model.ManagedAsset) error
	UpdateAssetStatus(assetID string, status string, employeeID sql.NullString) error
}

type assetRepository struct {
	db *sql.DB
}

func NewAssetRepository(db *sql.DB) AssetRepository {
	return &assetRepository{db: db}
}

func (r *assetRepository) GetAssets(status string) ([]model.ManagedAsset, error) {
	query := `
	SELECT a.asset_id, a.item_id, COALESCE(i.item_name, ''), a.serial_number, a.status, COALESCE(a.employee_id, ''), COALESCE(e.employee_name, '')
	FROM managed_assets a
	LEFT JOIN items i ON a.item_id = i.item_id
	LEFT JOIN employees e ON a.employee_id = e.employee_id
	WHERE 1=1`

	args := make([]interface{}, 0)
	if status != "" {
		query += " AND a.status = ?"
		args = append(args, status)
	}
	query += " ORDER BY a.asset_id DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.ManagedAsset, 0)
	for rows.Next() {
		var a model.ManagedAsset
		if err := rows.Scan(&a.AssetID, &a.ItemID, &a.ItemName, &a.SerialNumber, &a.Status, &a.EmployeeID, &a.EmployeeName); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, nil
}

func (r *assetRepository) GetAssetsByEmployee(employeeID string) ([]model.ManagedAsset, error) {
	query := `
	SELECT a.asset_id, a.item_id, COALESCE(i.item_name, ''), a.serial_number, a.status, COALESCE(a.employee_id, ''), COALESCE(e.employee_name, '')
	FROM managed_assets a
	LEFT JOIN items i ON a.item_id = i.item_id
	LEFT JOIN employees e ON a.employee_id = e.employee_id
	WHERE a.employee_id = ? ORDER BY a.asset_id DESC`

	rows, err := r.db.Query(query, employeeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.ManagedAsset, 0)
	for rows.Next() {
		var a model.ManagedAsset
		if err := rows.Scan(&a.AssetID, &a.ItemID, &a.ItemName, &a.SerialNumber, &a.Status, &a.EmployeeID, &a.EmployeeName); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, nil
}

func (r *assetRepository) GetAssetByID(assetID string) (*model.ManagedAsset, error) {
	query := `SELECT asset_id, item_id, serial_number, status, COALESCE(employee_id, '') FROM managed_assets WHERE asset_id = ?`
	var a model.ManagedAsset
	err := r.db.QueryRow(query, assetID).Scan(&a.AssetID, &a.ItemID, &a.SerialNumber, &a.Status, &a.EmployeeID)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *assetRepository) GetNextAssetID() (string, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM managed_assets").Scan(&count)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("AST-%04d", count+1), nil
}

func (r *assetRepository) CreateAsset(asset *model.ManagedAsset) error {
	query := `INSERT INTO managed_assets (asset_id, item_id, serial_number, status) VALUES (?, ?, ?, '保管中')`
	_, err := r.db.Exec(query, asset.AssetID, asset.ItemID, asset.SerialNumber)
	return err
}

func (r *assetRepository) UpdateAssetStatus(assetID string, status string, employeeID sql.NullString) error {
	query := `UPDATE managed_assets SET status = ?, employee_id = ? WHERE asset_id = ?`
	_, err := r.db.Exec(query, status, employeeID, assetID)
	return err
}
