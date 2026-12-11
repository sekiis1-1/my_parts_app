package repository

// import (
// 	"fmt"
// 	"my_parts_app/internal/model"

// 	"gorm.io/gorm"
// )

// type AssetRepository interface {
// 	GetAssets(status string) ([]model.ManagedAsset, error)
// 	GetAssetsByEmployee(employeeID string) ([]model.ManagedAsset, error)
// 	GetAssetByID(assetID string) (*model.ManagedAsset, error)
// 	GetNextAssetID() (string, error)
// 	CreateAsset(asset *model.ManagedAsset) error
// 	UpdateAssetStatus(assetID string, status string, employeeID interface{}) error
// }

// type assetRepository struct {
// 	db *gorm.DB
// }

// func NewAssetRepository(db *gorm.DB) AssetRepository {
// 	return &assetRepository{db: db}
// }

// func (r *assetRepository) GetAssets(status string) ([]model.ManagedAsset, error) {
// 	var list []model.ManagedAsset
// 	query := r.db.Table("managed_assets a").
// 		Select("a.asset_id, a.item_id, i.item_name, a.serial_number, a.status, a.employee_id, e.employee_name").
// 		Joins("LEFT JOIN items i ON a.item_id = i.item_id").
// 		Joins("LEFT JOIN employees e ON a.employee_id = e.employee_id")

// 	if status != "" {
// 		query = query.Where("a.status = ?", status)
// 	}

// 	err := query.Order("a.asset_id DESC").Scan(&list).Error
// 	return list, err
// }

// func (r *assetRepository) GetAssetsByEmployee(employeeID string) ([]model.ManagedAsset, error) {
// 	var list []model.ManagedAsset
// 	err := r.db.Table("managed_assets a").
// 		Select("a.asset_id, a.item_id, i.item_name, a.serial_number, a.status, a.employee_id, e.employee_name").
// 		Joins("LEFT JOIN items i ON a.item_id = i.item_id").
// 		Joins("LEFT JOIN employees e ON a.employee_id = e.employee_id").
// 		Where("a.employee_id = ?", employeeID).
// 		Order("a.asset_id DESC").
// 		Scan(&list).Error
// 	return list, err
// }

// func (r *assetRepository) GetAssetByID(assetID string) (*model.ManagedAsset, error) {
// 	var a model.ManagedAsset
// 	err := r.db.Where("asset_id = ?", assetID).Take(&a).Error
// 	if err != nil {
// 		return nil, err
// 	}
// 	return &a, nil
// }

// func (r *assetRepository) GetNextAssetID() (string, error) {
// 	var count int64
// 	err := r.db.Model(&model.ManagedAsset{}).Count(&count).Error
// 	if err != nil {
// 		return "", err
// 	}
// 	return fmt.Sprintf("AST-%04d", count+1), nil
// }

// func (r *assetRepository) CreateAsset(asset *model.ManagedAsset) error {
// 	if asset.Status == "" {
// 		asset.Status = "保管中"
// 	}
// 	return r.db.Create(asset).Error
// }

// func (r *assetRepository) UpdateAssetStatus(assetID string, status string, employeeID interface{}) error {
// 	return r.db.Model(&model.ManagedAsset{}).
// 		Where("asset_id = ?", assetID).
// 		Updates(map[string]interface{}{
// 			"status":      status,
// 			"employee_id": employeeID,
// 		}).Error
// }
