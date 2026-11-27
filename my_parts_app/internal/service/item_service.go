package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/utils"
	"time"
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
	// 1. string_utils.go の関数を使って品名と型式を正規化
	// 品名は NormalizeItemName（カナ/漢字直後のハイフン類→'ー'、英数字直後→'-'）、型式は NormalizeText に統一
	item.ItemName = utils.NormalizeItemName(item.ItemName)
	item.ItemNumber = utils.NormalizeText(item.ItemNumber)

	if item.ItemName == "" {
		return fmt.Errorf("品目名は必須です")
	}

	if item.SmallCategoryID == "" {
		item.SmallCategoryID = "NOT"
	}

	// 2. サーバー側での重複チェック（新規登録時、または品名・型式が変更された時）
	// 同一の [品名] かつ [型式] を持つ既存レコードが他に存在しないかチェック
	existingList, err := s.itemRepo.GetAllItems()
	if err == nil {
		for _, existing := range existingList {
			// 編集時の自レコード自身との重複は除外する
			if item.ItemID != "" && existing.ItemID == item.ItemID {
				continue
			}
			if utils.NormalizeItemName(existing.ItemName) == item.ItemName &&
				utils.NormalizeText(existing.ItemNumber) == item.ItemNumber {
				return fmt.Errorf("品名[%s]と型式[%s]が同一の品目がすでに存在します (既存ID: %s)", item.ItemName, item.ItemNumber, existing.ItemID)
			}
		}
	}

	// ItemIDが空の場合は自動採番を実行
	if item.ItemID == "" {
		nextID, err := s.GenerateNextItemID(item.SmallCategoryID)
		if err != nil {
			return err
		}
		item.ItemID = nextID

		// 新規登録時の売価更新日時を設定
		now := time.Now()
		item.SellingPriceUpdatedAt = &now
	} else {
		// ★ 既存更新の場合：DBから既存データを取得して売価の変更をチェック
		existingItem, err := s.itemRepo.GetItemByID(item.ItemID)
		if err == nil && existingItem != nil {
			// 売価に変更があった場合、または売価更新日時が未設定の場合
			if existingItem.SellingPrice != item.SellingPrice || item.SellingPriceUpdatedAt == nil {
				now := time.Now()
				item.SellingPriceUpdatedAt = &now
			} else {
				// 売価が変わっていない場合は既存の売価更新日時を維持
				item.SellingPriceUpdatedAt = existingItem.SellingPriceUpdatedAt
			}
		} else {
			now := time.Now()
			item.SellingPriceUpdatedAt = &now
		}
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
