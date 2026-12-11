package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/utils"
	"strconv"
	"strings"
	"time"

	"github.com/cockroachdb/errors"
	"gorm.io/gorm"
)

type ItemService interface {
	UpsertItem(item *model.Item) error
	GetAllItems() ([]model.Item, error)
	GetItemByID(id string) (*model.Item, error)
	GetItemByItemNumber(ItemNumber string) (*model.Item, error)
	GenerateNextItemID(smallCategoryID string) (string, error)
}

type itemService struct {
	itemRepo repository.ItemRepository
}

func NewItemService(itemRepo repository.ItemRepository) ItemService {
	return &itemService{
		itemRepo: itemRepo,
	}
}

// WithTx はトランザクションをバインドしたサービスを返します
func (s *itemService) WithTx(tx *gorm.DB) ItemService {
	if tx == nil {
		return s
	}
	if tc, ok := s.itemRepo.(interface{ WithTx(*gorm.DB) repository.ItemRepository }); ok {
		return &itemService{itemRepo: tc.WithTx(tx)}
	}
	return s
}

func (s *itemService) UpsertItem(item *model.Item) error {
	if item == nil {
		return errors.New("品目データが指定されていません")
	}

	// 0. 各文字列フィールドの前後空白（全角・半角）を除去
	utils.TrimStrings(
		&item.ItemID,
		&item.SmallCategoryID,
		&item.ItemType,
		&item.Maker,
		&item.Unit,
		&item.Notes,
	)

	// 1. string_utils.go の関数を使って品名と型式を正規化
	// 品名は NormalizeItemName（カナ/漢字直後のハイフン類→'ー'、英数字直後→'-'）、型式は NormalizeText に統一
	item.ItemName = utils.NormalizeItemName(item.ItemName)
	item.ItemNumber = utils.NormalizeText(item.ItemNumber)

	if item.ItemName == "" {
		return errors.New("品目名は必須です")
	}
	if item.SellingPrice < 0 {
		return errors.New("売価は0以上で指定してください")
	}
	if item.ReorderPoint < 0 {
		return errors.New("発注点は0以上で指定してください")
	}

	item.SmallCategoryID = utils.DefaultIfEmpty(item.SmallCategoryID, "NOT")

	// 2. サーバー側での重複チェック（新規登録時、または品名・型式が変更された時）
	// 同一の [品名] かつ [型式] を持つ既存レコードが他に存在しないかチェック
	existingList, err := s.itemRepo.GetAllItems()
	if err != nil {
		return errors.Wrap(err, "重複チェックエラー")
	}
	for _, existing := range existingList {
		// 編集時の自レコード自身との重複は除外する
		if item.ItemID != "" && existing.ItemID == item.ItemID {
			continue
		}
		if utils.NormalizeItemName(existing.ItemName) == item.ItemName &&
			utils.NormalizeText(existing.ItemNumber) == item.ItemNumber {
			return errors.Errorf("品名[%s]と型式[%s]が同一の品目がすでに存在します (既存ID: %s)", item.ItemName, item.ItemNumber, existing.ItemID)
		}
	}

	// 3. 自動採番と売価更新日時の判定
	if item.ItemID == "" {
		nextID, err := s.GenerateNextItemID(item.SmallCategoryID)
		if err != nil {
			return errors.Wrapf(err, "品目ID採番エラー (SmallCategoryID: %s)", item.SmallCategoryID)
		}
		item.ItemID = nextID

		// 新規登録時の売価更新日時を設定（指定済みでない場合のみ現在時刻を補完）
		if item.SellingPriceUpdatedAt == nil || item.SellingPriceUpdatedAt.IsZero() {
			now := time.Now()
			item.SellingPriceUpdatedAt = &now
		}
	} else {
		// 既存更新の場合：DBから既存データを取得して売価の変更をチェック
		existingItem, err := s.itemRepo.GetItemByID(item.ItemID)
		if err != nil {
			return errors.Wrapf(err, "既存品目の取得に失敗しました (ItemID: %s)", item.ItemID)
		}
		if existingItem != nil {
			// 売価に変更があった場合、または既存レコードの売価更新日時が未設定の場合のみ更新
			if existingItem.SellingPrice != item.SellingPrice ||
				existingItem.SellingPriceUpdatedAt == nil ||
				existingItem.SellingPriceUpdatedAt.IsZero() {
				now := time.Now()
				item.SellingPriceUpdatedAt = &now
			} else {
				// 売価が変わっていない場合は既存の売価更新日時を維持
				item.SellingPriceUpdatedAt = existingItem.SellingPriceUpdatedAt
			}
		} else if item.SellingPriceUpdatedAt == nil || item.SellingPriceUpdatedAt.IsZero() {
			// ID指定での新規登録（CSVインポート等）で日時未指定の場合のみ現在時刻を設定
			now := time.Now()
			item.SellingPriceUpdatedAt = &now
		}
	}

	// デフォルト値の補完および品目タイプ検証（PARTS / SERVICE のみ許容）
	item.ItemType = normalizeAndDefaultItemType(item.ItemType)
	if item.ItemType != "PARTS" && item.ItemType != "SERVICE" {
		return errors.Errorf("品目タイプは PARTS または SERVICE を指定してください: %s", item.ItemType)
	}
	item.Unit = utils.DefaultIfEmpty(item.Unit, "個")

	if err := s.itemRepo.UpsertItem(item); err != nil {
		return errors.Wrapf(err, "品目保存エラー (ItemID: %s)", item.ItemID)
	}

	// DB保存後の最新状態（updated_at や JOIN取得される small_category_name 等）を呼び出し元に反映
	saved, err := s.itemRepo.GetItemByID(item.ItemID)
	if err != nil {
		return errors.Wrapf(err, "保存後の品目再取得エラー (ItemID: %s)", item.ItemID)
	}
	if saved != nil {
		*item = *saved
	}
	return nil
}

// UpsertItemFromCSV は重複検証済みのCSV行を高速かつCSV日時を保持して登録・更新します
func (s *itemService) UpsertItemFromCSV(item *model.Item) error {
	if item == nil {
		return errors.New("品目データが指定されていません")
	}

	utils.TrimStrings(
		&item.ItemID,
		&item.SmallCategoryID,
		&item.ItemType,
		&item.Maker,
		&item.Unit,
		&item.Notes,
	)

	item.ItemID = utils.NormalizeText(item.ItemID)
	item.SmallCategoryID = utils.DefaultIfEmpty(utils.NormalizeText(item.SmallCategoryID), "NOT")
	item.ItemName = utils.NormalizeItemName(item.ItemName)
	item.ItemNumber = utils.NormalizeText(item.ItemNumber)

	if item.ItemName == "" {
		return errors.New("品目名は必須です")
	}
	if item.SellingPrice < 0 {
		return errors.New("売価は0以上で指定してください")
	}
	if item.ReorderPoint < 0 {
		return errors.New("発注点は0以上で指定してください")
	}

	if item.ItemID == "" {
		nextID, err := s.GenerateNextItemID(item.SmallCategoryID)
		if err != nil {
			return errors.Wrapf(err, "CSV品目ID採番エラー (SmallCategoryID: %s)", item.SmallCategoryID)
		}
		item.ItemID = nextID
	}

	if item.SellingPriceUpdatedAt == nil || item.SellingPriceUpdatedAt.IsZero() {
		now := time.Now()
		item.SellingPriceUpdatedAt = &now
	}

	item.ItemType = normalizeAndDefaultItemType(item.ItemType)
	if item.ItemType != "PARTS" && item.ItemType != "SERVICE" {
		return errors.Errorf("品目タイプは PARTS または SERVICE を指定してください: %s", item.ItemType)
	}
	item.Unit = utils.DefaultIfEmpty(item.Unit, "個")

	if err := s.itemRepo.UpsertItem(item); err != nil {
		return errors.Wrapf(err, "CSV品目保存エラー (ItemID: %s)", item.ItemID)
	}
	return nil
}

func (s *itemService) GetAllItems() ([]model.Item, error) {
	list, err := s.itemRepo.GetAllItems()
	if err != nil {
		return nil, errors.Wrap(err, "品目一覧取得エラー")
	}
	return list, nil
}

func (s *itemService) GetItemByID(id string) (*model.Item, error) {
	if id == "" {
		return nil, errors.New("品目IDを指定してください")
	}
	item, err := s.itemRepo.GetItemByID(id)
	if err != nil {
		return nil, errors.Wrapf(err, "品目取得エラー (ItemID: %s)", id)
	}
	return item, nil
}

func (s *itemService) GetItemByItemNumber(itemNumber string) (*model.Item, error) {
	if itemNumber == "" {
		return nil, nil
	}
	item, err := s.itemRepo.GetItemByItemNumber(itemNumber)
	if err != nil {
		return nil, errors.Wrapf(err, "型式による品目取得エラー (ItemNumber: %s)", itemNumber)
	}
	return item, nil
}

// GenerateNextItemID: small_category_id (例: MOT, SHV) を使用して 「ITM-{small_category_id}-{4桁連番}」 を生成
func (s *itemService) GenerateNextItemID(smallCategoryID string) (string, error) {
	utils.TrimStrings(&smallCategoryID)
	if smallCategoryID == "" {
		smallCategoryID = "NOT" // 未指定時のデフォルト小分類ID
	}

	prefix := fmt.Sprintf("ITM-%s-", smallCategoryID)
	existingIDs, err := s.itemRepo.GetItemIDsByPrefix(prefix)
	if err != nil {
		return "", errors.Wrapf(err, "採番エラー (prefix: %s)", prefix)
	}

	maxSeq := 0
	for _, id := range existingIDs {
		suffix := strings.TrimPrefix(id, prefix)
		if seq, convErr := strconv.Atoi(suffix); convErr == nil && seq > maxSeq {
			maxSeq = seq
		}
	}

	return fmt.Sprintf("ITM-%s-%04d", smallCategoryID, maxSeq+1), nil
}

func normalizeAndDefaultItemType(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "PARTS"
	}
	switch trimmed {
	case "パーツ":
		return "PARTS"
	case "サービス":
		return "SERVICE"
	default:
		return strings.ToUpper(trimmed)
	}
}
