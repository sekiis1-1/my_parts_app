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

// SupplierService は仕入先マスタのビジネスロジックを抽象化するインターフェースです
type SupplierService interface {
	UpsertSupplier(supplier *model.Supplier) error
	GetAllSuppliers() ([]model.Supplier, error)
	GenerateNextSupplierID() (string, error)

	// Phase 4 追加メソッド
	UpsertSupplierItem(si *model.SupplierItem) error
	UpsertSupplierItemOnly(si *model.SupplierItem) error
	GetSupplierItemsBySupplierID(supplierID string) ([]model.SupplierItem, error)
	GetSupplierItemsByItemID(itemID string) ([]model.SupplierItem, error)
	AddItemPrice(ip *model.ItemPrice) error
	UpsertItemPriceFromCSV(ip *model.ItemPrice) error
	GetPriceHistory(supplierID, itemID string) ([]model.ItemPrice, error)

	GetAllSupplierItems() ([]model.SupplierItem, error)
	GetAllItemPrices() ([]model.ItemPrice, error)

	ValidateAndGetSupplierID(supplierName string) (string, error)
}

type supplierService struct {
	repo repository.SupplierRepository
}

// NewSupplierService は新しい SupplierService を作成します
func NewSupplierService(repo repository.SupplierRepository) SupplierService {
	return &supplierService{repo: repo}
}

// WithTx はトランザクションをバインドしたサービスを返します
func (s *supplierService) WithTx(tx *gorm.DB) SupplierService {
	if tx == nil {
		return s
	}
	if tc, ok := s.repo.(interface{ WithTx(*gorm.DB) repository.SupplierRepository }); ok {
		return &supplierService{repo: tc.WithTx(tx)}
	}
	return s
}

// UpsertSupplier は仕入先マスタのレコードを挿入または更新します
func (s *supplierService) UpsertSupplier(sup *model.Supplier) error {
	// 各種フィールドの空白一括トリミング
	utils.TrimStrings(&sup.SupplierID, &sup.SupplierName, &sup.ContactPerson, &sup.Notes)

	if sup.SupplierID == "" || sup.SupplierName == "" {
		return errors.New("仕入先IDおよび仕入先名は必須です")
	}

	// IDと名称、連絡先・メールの正規化
	sup.SupplierID = utils.NormalizeText(sup.SupplierID)
	sup.SupplierName = utils.NormalizeSymbols(sup.SupplierName)
	sup.Phone = utils.SanitizePhone(sup.Phone)
	sup.Email = utils.SanitizeEmail(sup.Email)
	existingList, err := s.repo.GetAllSuppliers()
	if err != nil {
		return errors.Wrap(err, "仕入先重複チェック用の既存仕入先取得エラー")
	}
	targetNorm := utils.NormalizeCompanyName(sup.SupplierName)
	for _, existing := range existingList {
		if existing.SupplierID != sup.SupplierID && utils.NormalizeCompanyName(existing.SupplierName) == targetNorm {
			// 既存仕入先と重複している場合は既存レコードのIDへ寄せて処理
			sup.SupplierID = existing.SupplierID
			sup.SupplierName = existing.SupplierName
			break
		}
	}
	if err := s.repo.UpsertSupplier(sup); err != nil {
		return errors.Wrapf(err, "仕入先保存エラー (SupplierID: %s)", sup.SupplierID)
	}
	return nil
}

// GetAllSuppliers は仕入先マスタの全レコードを取得します
func (s *supplierService) GetAllSuppliers() ([]model.Supplier, error) {
	list, err := s.repo.GetAllSuppliers()
	if err != nil {
		return nil, errors.Wrap(err, "仕入先一覧取得エラー")
	}
	return list, nil
}

// 取扱品目の更新および初回単価の同期記録
func (s *supplierService) UpsertSupplierItem(si *model.SupplierItem) error {
	if si.SupplierID == "" || si.ItemID == "" {
		return errors.New("仕入先IDおよび品目IDは必須です")
	}

	// 1. 取扱品目の登録・更新
	if err := s.repo.UpsertSupplierItem(si); err != nil {
		return errors.Wrapf(err, "仕入先取扱品目保存エラー (SupplierID: %s, ItemID: %s)", si.SupplierID, si.ItemID)
	}

	// 2. もしリクエスト時に初期仕入単価(latest_purchase_price)が含まれている場合、単価履歴にも新規追加
	if si.LatestPurchasePrice > 0 {
		priceRecord := &model.ItemPrice{
			SupplierID:     si.SupplierID,
			ItemID:         si.ItemID,
			PurchasePrice:  si.LatestPurchasePrice,
			StartDate:      time.Now(),
			RevisionReason: "取扱品目追加時設定",
		}
		if err := s.repo.AddItemPrice(nil, priceRecord); err != nil {
			return errors.Wrapf(err, "初回仕入単価履歴登録エラー (SupplierID: %s, ItemID: %s)", si.SupplierID, si.ItemID)
		}
	}

	return nil
}

// UpsertSupplierItemOnly は単価履歴を自動追加せずに仕入先取扱設定のみを登録・更新します（CSVインポート用）
func (s *supplierService) UpsertSupplierItemOnly(si *model.SupplierItem) error {
	utils.TrimStrings(&si.SupplierID, &si.ItemID, &si.SupplierItemNumber)
	si.SupplierID = utils.NormalizeText(si.SupplierID)
	si.ItemID = utils.NormalizeText(si.ItemID)

	if si.SupplierID == "" || si.ItemID == "" {
		return errors.New("仕入先IDおよび品目IDは必須です")
	}
	if si.LeadTimeDays < 0 || si.MinOrderQty < 0 || si.PackingUnitQty < 0 {
		return errors.New("納入日数・最小発注数量・梱包単位数量は0以上で指定してください")
	}
	if err := s.repo.UpsertSupplierItem(si); err != nil {
		return errors.Wrapf(err, "CSV仕入先取扱品目保存エラー (SupplierID: %s, ItemID: %s)", si.SupplierID, si.ItemID)
	}
	return nil
}

// 改定単価の追加登録
func (s *supplierService) AddItemPrice(ip *model.ItemPrice) error {
	utils.TrimStrings(&ip.SupplierID, &ip.ItemID)

	if ip.SupplierID == "" || ip.ItemID == "" {
		return errors.New("仕入先IDおよび品目IDは必須です")
	}
	if ip.PurchasePrice < 0 {
		return errors.New("仕入単価は0以上を指定してください")
	}

	// ID類の正規化
	ip.SupplierID = utils.NormalizeText(ip.SupplierID)
	ip.ItemID = utils.NormalizeText(ip.ItemID)

	// 改定理由が空の場合はデフォルト値を設定 (DefaultIfEmpty の活用)
	ip.RevisionReason = utils.DefaultIfEmpty(ip.RevisionReason, "最新仕入価格")

	if err := s.repo.AddItemPrice(nil, ip); err != nil {
		return errors.Wrapf(err, "仕入単価履歴追加エラー (SupplierID: %s, ItemID: %s)", ip.SupplierID, ip.ItemID)
	}
	return nil
}

// UpsertItemPriceFromCSV はCSVインポート用に単価履歴を登録・更新します
func (s *supplierService) UpsertItemPriceFromCSV(ip *model.ItemPrice) error {
	utils.TrimStrings(&ip.SupplierID, &ip.ItemID, &ip.RevisionReason)
	ip.SupplierID = utils.NormalizeText(ip.SupplierID)
	ip.ItemID = utils.NormalizeText(ip.ItemID)

	if ip.SupplierID == "" || ip.ItemID == "" {
		return errors.New("仕入先IDおよび品目IDは必須です")
	}
	if ip.PurchasePrice < 0 {
		return errors.New("仕入単価は0以上を指定してください")
	}
	if ip.StartDate.IsZero() {
		return errors.New("適用開始日は必須です")
	}

	ip.RevisionReason = utils.DefaultIfEmpty(ip.RevisionReason, "最新仕入価格")
	if err := s.repo.UpsertItemPriceFromCSV(ip); err != nil {
		return errors.Wrapf(err, "CSV仕入単価履歴保存エラー (PriceID: %d, SupplierID: %s, ItemID: %s)", ip.PriceID, ip.SupplierID, ip.ItemID)
	}
	return nil
}

func (s *supplierService) GetSupplierItemsBySupplierID(supplierID string) ([]model.SupplierItem, error) {
	if supplierID == "" {
		return nil, errors.New("supplier_id を指定してください")
	}
	list, err := s.repo.GetSupplierItemsBySupplierID(supplierID)
	if err != nil {
		return nil, errors.Wrapf(err, "仕入先別取扱品目取得エラー (SupplierID: %s)", supplierID)
	}
	return list, nil
}

func (s *supplierService) GetSupplierItemsByItemID(itemID string) ([]model.SupplierItem, error) {
	if itemID == "" {
		return nil, errors.New("item_id を指定してください")
	}
	list, err := s.repo.GetSupplierItemsByItemID(itemID)
	if err != nil {
		return nil, errors.Wrapf(err, "品目別取扱仕入先取得エラー (ItemID: %s)", itemID)
	}
	return list, nil
}

func (s *supplierService) GetPriceHistory(supplierID, itemID string) ([]model.ItemPrice, error) {
	if supplierID == "" || itemID == "" {
		return nil, errors.New("supplier_id と item_id の両方を指定してください")
	}
	list, err := s.repo.GetPriceHistory(supplierID, itemID)
	if err != nil {
		return nil, errors.Wrapf(err, "仕入単価履歴取得エラー (SupplierID: %s, ItemID: %s)", supplierID, itemID)
	}
	return list, nil
}

func (s *supplierService) GetAllSupplierItems() ([]model.SupplierItem, error) {
	list, err := s.repo.GetAllSupplierItems()
	if err != nil {
		return nil, errors.Wrap(err, "全仕入先取扱品目取得エラー")
	}
	return list, nil
}

func (s *supplierService) GetAllItemPrices() ([]model.ItemPrice, error) {
	list, err := s.repo.GetAllItemPrices()
	if err != nil {
		return nil, errors.Wrap(err, "全単価履歴取得エラー")
	}
	return list, nil
}

func (s *supplierService) GenerateNextSupplierID() (string, error) {
	suppliers, err := s.repo.GetAllSuppliers()
	if err != nil {
		return "", errors.Wrap(err, "採番用仕入先一覧取得エラー")
	}
	return nextSupplierIDFromList(suppliers), nil
}

func nextSupplierIDFromList(suppliers []model.Supplier) string {
	maxSeq := 0
	for _, sup := range suppliers {
		if strings.HasPrefix(sup.SupplierID, "SUP-") {
			suffix := strings.TrimPrefix(sup.SupplierID, "SUP-")
			if seq, convErr := strconv.Atoi(suffix); convErr == nil && seq > maxSeq {
				maxSeq = seq
			}
		}
	}
	return fmt.Sprintf("SUP-%03d", maxSeq+1)
}

func (s *supplierService) ValidateAndGetSupplierID(supplierName string) (string, error) {
	// 1. 前後空白除去（空の場合はデフォルト仕入先IDを返却）
	utils.TrimStrings(&supplierName)
	if supplierName == "" {
		return "SUP-001", nil
	}

	suppliers, err := s.repo.GetAllSuppliers()
	if err != nil {
		return "", errors.Wrap(err, "仕入先検証用一覧取得エラー")
	}

	// 2. 既存の supplier_id との一致を確認（ID指定CSVへの対応）
	normalizedID := utils.NormalizeText(supplierName)
	for _, sup := range suppliers {
		if strings.EqualFold(utils.NormalizeText(sup.SupplierID), normalizedID) {
			return sup.SupplierID, nil
		}
	}

	// 3. 表示用の記号・空白のみ正規化（法人格や大文字・小文字は維持）
	cleaned := utils.NormalizeSymbols(supplierName)
	if cleaned == "" {
		return "SUP-001", nil
	}

	// 4. 名称一致を検証（比較用キーは法人格除去・小文字化）
	targetNormalized := utils.NormalizeCompanyName(cleaned)
	if targetNormalized != "" {
		for _, sup := range suppliers {
			if utils.NormalizeCompanyName(sup.SupplierName) == targetNormalized {
				return sup.SupplierID, nil
			}
		}
	}

	// 5. 一致しない場合：最大連番+1で採番し、新規仕入先として登録
	nextID := nextSupplierIDFromList(suppliers)
	newSup := model.Supplier{
		SupplierID:   nextID,
		SupplierName: cleaned,
	}

	if err := s.repo.UpsertSupplier(&newSup); err != nil {
		return "", errors.Wrapf(err, "新規仕入先自動登録エラー (SupplierID: %s)", nextID)
	}
	return nextID, nil
}
