package service

import (
	"fmt"

	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
)

type ItemService struct {
	repo *repository.ItemRepository
}

func NewItemService(repo *repository.ItemRepository) *ItemService {
	return &ItemService{repo: repo}
}

func (s *ItemService) GetItems() ([]model.Item, error) {
	return s.repo.GetAll()
}

func (s *ItemService) CreateItem(item *model.Item) error {
	if item.ItemName == "" {
		return fmt.Errorf("品名は必須項目です")
	}
	if item.SmallCategoryID == "" {
		item.SmallCategoryID = "SM-01" // デフォルトの小分類
	}

	// 自動採番ロジック
	if item.ItemID == "" {
		// 1. 現在の該当小分類の登録件数を取得
		count, err := s.repo.GetCountBySmallCategory(item.SmallCategoryID)
		if err != nil {
			return fmt.Errorf("採番処理に失敗しました: %w", err)
		}

		// 2. プレフィックス（接頭辞）を設定（本来はカテゴリマスタから取得）
		prefix := "RLY"

		// 3. 件数+1 を5桁ゼロ埋めでフォーマット (例: ITM-RLY-00001)
		item.ItemID = fmt.Sprintf("ITM-%s-%05d", prefix, count+1)
	}

	return s.repo.Create(item)
}
