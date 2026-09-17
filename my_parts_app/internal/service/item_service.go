package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
)

type ItemService interface {
	UpsertItem(item *model.Item) error
	GetAllItems() ([]model.Item, error)
	GetItemByID(id string) (*model.Item, error)
	GetItemByItemNumber(ItemNumber string) (*model.Item, error)
	GenerateNextItemID(smallCategoryID string) (string, error)
}

type itemService struct {
	itemRepo     repository.ItemRepository
	categoryRepo repository.CategoryRepository
}

func NewItemService(itemRepo repository.ItemRepository, categoryRepo repository.CategoryRepository) ItemService {
	return &itemService{
		itemRepo:     itemRepo,
		categoryRepo: categoryRepo,
	}
}

func (s *itemService) UpsertItem(item *model.Item) error {
	if item.ItemName == "" {
		return fmt.Errorf("品目名は必須です")
	}

	if item.SmallCategoryID == "" {
		item.SmallCategoryID = "NOT"
	}

	// ItemIDが空の場合は自動採番を実行
	if item.ItemID == "" {
		nextID, err := s.GenerateNextItemID(item.SmallCategoryID)
		if err != nil {
			return err
		}
		item.ItemID = nextID
	}

	// 単位が空の場合の補完
	if item.Unit == "" {
		item.Unit = "個"
	}

	return s.itemRepo.UpsertItem(item)
}

func (s *itemService) GetAllItems() ([]model.Item, error) {
	return s.itemRepo.GetAllItems()
}

func (s *itemService) GetItemByID(id string) (*model.Item, error) {
	if id == "" {
		return nil, fmt.Errorf("品目IDを指定してください")
	}
	return s.itemRepo.GetItemByID(id)
}

func (s *itemService) GetItemByItemNumber(itemNumber string) (*model.Item, error) {
	if itemNumber == "" {
		return nil, nil
	}
	return s.itemRepo.GetItemByItemNumber(itemNumber)
}

// GenerateNextItemID: small_category_id (例: MOT, SHV) を使用して 「ITM-{small_category_id}-{4桁連番}」 を生成
func (s *itemService) GenerateNextItemID(smallCategoryID string) (string, error) {
	if smallCategoryID == "" {
		smallCategoryID = "NOT" // 未指定時のデフォルト小分類ID
	}

	prefix := fmt.Sprintf("ITM-%s-", smallCategoryID)
	count, err := s.itemRepo.GetCountByPrefix(prefix)
	if err != nil {
		return "", fmt.Errorf("採番エラー: %w", err)
	}

	return fmt.Sprintf("ITM-%s-%04d", smallCategoryID, count+1), nil
}
