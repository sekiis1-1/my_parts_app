package service

// import (
// 	"database/sql"
// 	"fmt"
// 	"my_parts_app/internal/model"
// 	"my_parts_app/internal/repository"
// )

// type AssetService interface {
// 	GetAssets(status string) ([]model.ManagedAsset, error)
// 	GetAssetsByEmployee(employeeID string) ([]model.ManagedAsset, error)
// 	RegisterAsset(asset *model.ManagedAsset) error
// 	AssignAsset(assetID, employeeID string) error
// 	ReturnAsset(assetID string) error
// }

// type assetService struct {
// 	repo repository.AssetRepository
// }

// func NewAssetService(repo repository.AssetRepository) AssetService {
// 	return &assetService{repo: repo}
// }

// func (s *assetService) GetAssets(status string) ([]model.ManagedAsset, error) {
// 	return s.repo.GetAssets(status)
// }

// func (s *assetService) GetAssetsByEmployee(employeeID string) ([]model.ManagedAsset, error) {
// 	if employeeID == "" {
// 		return nil, fmt.Errorf("社員IDが指定されていません")
// 	}
// 	return s.repo.GetAssetsByEmployee(employeeID)
// }

// func (s *assetService) RegisterAsset(asset *model.ManagedAsset) error {
// 	if asset.ItemID == "" || asset.SerialNumber == "" {
// 		return fmt.Errorf("品目IDおよびシリアル番号は必須です")
// 	}

// 	nextID, err := s.repo.GetNextAssetID()
// 	if err != nil {
// 		return fmt.Errorf("資産ID生成失敗: %w", err)
// 	}
// 	asset.AssetID = nextID
// 	asset.Status = "保管中"

// 	return s.repo.CreateAsset(asset)
// }

// func (s *assetService) AssignAsset(assetID, employeeID string) error {
// 	if assetID == "" || employeeID == "" {
// 		return fmt.Errorf("資産IDおよび社員IDは必須です")
// 	}

// 	asset, err := s.repo.GetAssetByID(assetID)
// 	if err != nil {
// 		return fmt.Errorf("対象の資産が見つかりません: %w", err)
// 	}
// 	if asset.Status == "貸与中" {
// 		return fmt.Errorf("この資産は既に貸与されています")
// 	}

// 	empNull := sql.NullString{String: employeeID, Valid: true}
// 	return s.repo.UpdateAssetStatus(assetID, "貸与中", empNull)
// }

// func (s *assetService) ReturnAsset(assetID string) error {
// 	if assetID == "" {
// 		return fmt.Errorf("資産IDは必須です")
// 	}

// 	asset, err := s.repo.GetAssetByID(assetID)
// 	if err != nil {
// 		return fmt.Errorf("対象の資産が見つかりません: %w", err)
// 	}
// 	if asset.Status == "保管中" {
// 		return fmt.Errorf("この資産は既に保管中状態です")
// 	}

// 	empNull := sql.NullString{String: "", Valid: false}
// 	return s.repo.UpdateAssetStatus(assetID, "保管中", empNull)
// }
