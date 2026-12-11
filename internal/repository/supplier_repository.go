package repository

import (
	"my_parts_app/internal/model"
	"time"

	"github.com/cockroachdb/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SupplierRepository interface {
	UpsertSupplier(supplier *model.Supplier) error
	GetAllSuppliers() ([]model.Supplier, error)

	UpsertSupplierItem(si *model.SupplierItem) error
	EnsureSupplierItem(tx *gorm.DB, supplierID, itemID string) error
	GetSupplierItemsBySupplierID(supplierID string) ([]model.SupplierItem, error)
	GetSupplierItemsByItemID(itemID string) ([]model.SupplierItem, error)
	AddItemPrice(tx *gorm.DB, ip *model.ItemPrice) error
	UpsertItemPriceFromCSV(ip *model.ItemPrice) error
	GetPriceHistory(supplierID, itemID string) ([]model.ItemPrice, error)

	GetAllSupplierItems() ([]model.SupplierItem, error)
	GetAllItemPrices() ([]model.ItemPrice, error)
}

type supplierRepository struct {
	db *gorm.DB
}

func NewSupplierRepository(db *gorm.DB) SupplierRepository {
	return &supplierRepository{db: db}
}

// WithTx は指定されたトランザクションをバインドしたリポジトリを返します
func (r *supplierRepository) WithTx(tx *gorm.DB) SupplierRepository {
	if tx == nil {
		return r
	}
	return &supplierRepository{db: tx}
}

func (r *supplierRepository) UpsertSupplier(s *model.Supplier) error {
	if err := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "supplier_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"supplier_name", "contact_person", "phone", "email", "notes"}),
	}).Create(s).Error; err != nil {
		return errors.Wrapf(err, "仕入先登録・更新エラー (SupplierID: %s)", s.SupplierID)
	}
	return nil
}

func (r *supplierRepository) GetAllSuppliers() ([]model.Supplier, error) {
	var list []model.Supplier
	if err := r.db.Order("supplier_id ASC").Find(&list).Error; err != nil {
		return nil, errors.Wrap(err, "全仕入先取得エラー")
	}
	return list, nil
}

func (r *supplierRepository) UpsertSupplierItem(si *model.SupplierItem) error {
	if err := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "supplier_id"}, {Name: "item_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"supplier_item_number", "lead_time_days", "min_order_qty", "packing_unit_qty", "is_primary"}),
	}).Create(si).Error; err != nil {
		return errors.Wrapf(err, "仕入先取扱品目登録・更新エラー (SupplierID: %s, ItemID: %s)", si.SupplierID, si.ItemID)
	}
	return nil
}

// EnsureSupplierItem は指定した仕入先・品目の紐付けが存在しない場合のみ初期登録します（既存設定は上書きしません）
func (r *supplierRepository) EnsureSupplierItem(tx *gorm.DB, supplierID, itemID string) error {
	dbTx := tx
	if dbTx == nil {
		dbTx = r.db
	}
	if supplierID == "" || itemID == "" {
		return nil
	}
	si := model.SupplierItem{
		SupplierID:     supplierID,
		ItemID:         itemID,
		MinOrderQty:    1,
		PackingUnitQty: 1,
		IsPrimary:      false,
	}
	if err := dbTx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "supplier_id"}, {Name: "item_id"}},
		DoNothing: true,
	}).Create(&si).Error; err != nil {
		return errors.Wrapf(err, "仕入先取扱品目初期登録エラー (SupplierID: %s, ItemID: %s)", supplierID, itemID)
	}
	return nil
}

// start_date が同日の場合でも price_id が最大のものを一意に特定するサブクエリ
const subqueryLatestPrice = `(
	SELECT supplier_id, item_id, purchase_price
	FROM item_prices ip1
	WHERE price_id = (
		SELECT ip2.price_id
		FROM item_prices ip2
		WHERE ip2.supplier_id = ip1.supplier_id AND ip2.item_id = ip1.item_id
		ORDER BY ip2.start_date DESC, ip2.price_id DESC
		LIMIT 1
	)
) ip`

func (r *supplierRepository) GetSupplierItemsBySupplierID(supplierID string) ([]model.SupplierItem, error) {
	var list []model.SupplierItem
	if err := r.db.Table("supplier_items si").
		Select(`
			si.supplier_id,
			si.item_id,
			si.supplier_item_number,
			si.lead_time_days,
			si.min_order_qty,
			si.packing_unit_qty,
			si.is_primary,
			COALESCE(ip.purchase_price, 0) AS latest_purchase_price
		`).
		Joins("LEFT JOIN "+subqueryLatestPrice+" ON si.supplier_id = ip.supplier_id AND si.item_id = ip.item_id").
		Where("si.supplier_id = ?", supplierID).
		Order("si.item_id ASC").
		Scan(&list).Error; err != nil {
		return nil, errors.Wrapf(err, "仕入先別取扱品目取得エラー (SupplierID: %s)", supplierID)
	}

	return list, nil
}

func (r *supplierRepository) GetSupplierItemsByItemID(itemID string) ([]model.SupplierItem, error) {
	var list []model.SupplierItem
	if err := r.db.Table("supplier_items si").
		Select(`
			si.supplier_id,
			si.item_id,
			si.supplier_item_number,
			si.lead_time_days,
			si.min_order_qty,
			si.packing_unit_qty,
			si.is_primary,
			COALESCE(ip.purchase_price, 0) AS latest_purchase_price
		`).
		Joins("LEFT JOIN "+subqueryLatestPrice+" ON si.supplier_id = ip.supplier_id AND si.item_id = ip.item_id").
		Where("si.item_id = ?", itemID).
		Order("si.supplier_id ASC").
		Scan(&list).Error; err != nil {
		return nil, errors.Wrapf(err, "品目別取扱仕入先取得エラー (ItemID: %s)", itemID)
	}

	return list, nil
}

func (r *supplierRepository) AddItemPrice(tx *gorm.DB, ip *model.ItemPrice) error {
	// トランザクションが渡されていなければ通常の db を使用
	dbTx := tx
	if dbTx == nil {
		dbTx = r.db
	}

	if ip.StartDate.IsZero() {
		ip.StartDate = time.Now()
	}

	if ip.RevisionReason == "" {
		ip.RevisionReason = "最新仕入価格"
	}

	// CSVインポート等で price_id が明示指定されている場合、既存IDとの重複衝突を防ぐ
	if ip.PriceID > 0 {
		var existingByID model.ItemPrice
		errByID := dbTx.Where("price_id = ?", ip.PriceID).First(&existingByID).Error
		if errByID == nil {
			updates := map[string]interface{}{
				"supplier_id":     ip.SupplierID,
				"item_id":         ip.ItemID,
				"purchase_price":  ip.PurchasePrice,
				"start_date":      ip.StartDate,
				"revision_reason": ip.RevisionReason,
			}
			if !ip.UpdatedAt.IsZero() {
				updates["updated_at"] = ip.UpdatedAt
			}
			if err := dbTx.Model(&existingByID).Updates(updates).Error; err != nil {
				return errors.Wrapf(err, "単価履歴更新エラー (PriceID: %d)", ip.PriceID)
			}
			return nil
		}
		if !errors.Is(errByID, gorm.ErrRecordNotFound) {
			return errors.Wrapf(errByID, "単価履歴存在確認エラー (PriceID: %d)", ip.PriceID)
		}
	}

	// 1. 該当する仕入先・品目の「直近（最新）のレコード」を1件取得する
	var latest model.ItemPrice
	err := dbTx.Where("supplier_id = ? AND item_id = ?", ip.SupplierID, ip.ItemID).
		Order("start_date DESC, price_id DESC").
		First(&latest).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.Wrapf(err, "直近単価履歴取得エラー (SupplierID: %s, ItemID: %s)", ip.SupplierID, ip.ItemID)
	}

	// 2. 直近のレコードが存在し、かつ「今回の価格が直近の価格と全く同じ」場合
	if err == nil && latest.PurchasePrice == ip.PurchasePrice {
		// 新規作成はせず、既存の最新レコードの updated_at（および必要なら理由）を更新する
		updates := map[string]interface{}{}
		if ip.RevisionReason != "" {
			updates["revision_reason"] = ip.RevisionReason
		}

		// 該当レコードを更新 (GORMの autoUpdateTime により updated_at も自動で現在日時に更新されます)
		if len(updates) > 0 {
			if err := dbTx.Model(&latest).Updates(updates).Error; err != nil {
				return errors.Wrapf(err, "単価履歴更新日時更新エラー (PriceID: %d, SupplierID: %s, ItemID: %s)", latest.PriceID, ip.SupplierID, ip.ItemID)
			}
			return nil
		}
		// 更新する項目が特にない場合でも、updated_at だけ強制的に更新したい場合は以下のように記述できます
		if err := dbTx.Model(&latest).Update("updated_at", time.Now()).Error; err != nil {
			return errors.Wrapf(err, "単価履歴更新日時更新エラー (PriceID: %d, SupplierID: %s, ItemID: %s)", latest.PriceID, ip.SupplierID, ip.ItemID)
		}
		return nil
	}

	// 3. 履歴がまだない、または価格が前回から変更（値上げ・値下げ）された場合は新規作成
	if err := dbTx.Create(ip).Error; err != nil {
		return errors.Wrapf(err, "単価履歴作成エラー (SupplierID: %s, ItemID: %s)", ip.SupplierID, ip.ItemID)
	}
	return nil
}

// UpsertItemPriceFromCSV はCSVインポート用に price_id を主キーとして単価履歴を登録・更新します
func (r *supplierRepository) UpsertItemPriceFromCSV(ip *model.ItemPrice) error {
	if ip.PriceID <= 0 {
		return r.AddItemPrice(nil, ip)
	}

	if ip.RevisionReason == "" {
		ip.RevisionReason = "最新仕入価格"
	}
	updatedAt := ip.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = time.Now()
	}

	if err := r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "price_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"supplier_id":     ip.SupplierID,
			"item_id":         ip.ItemID,
			"purchase_price":  ip.PurchasePrice,
			"start_date":      ip.StartDate,
			"revision_reason": ip.RevisionReason,
			"updated_at":      updatedAt,
		}),
	}).Create(ip).Error; err != nil {
		return errors.Wrapf(err, "CSV単価履歴登録・更新エラー (PriceID: %d, SupplierID: %s, ItemID: %s)", ip.PriceID, ip.SupplierID, ip.ItemID)
	}
	return nil
}

func (r *supplierRepository) GetPriceHistory(supplierID, itemID string) ([]model.ItemPrice, error) {
	var list []model.ItemPrice
	if err := r.db.Where("supplier_id = ? AND item_id = ?", supplierID, itemID).
		Order("start_date DESC, price_id DESC").
		Find(&list).Error; err != nil {
		return nil, errors.Wrapf(err, "単価履歴取得エラー (SupplierID: %s, ItemID: %s)", supplierID, itemID)
	}
	return list, nil
}

func (r *supplierRepository) GetAllSupplierItems() ([]model.SupplierItem, error) {
	var list []model.SupplierItem
	if err := r.db.Table("supplier_items si").
		Select(`
			si.supplier_id,
			si.item_id,
			si.supplier_item_number,
			si.lead_time_days,
			si.min_order_qty,
			si.packing_unit_qty,
			si.is_primary,
			COALESCE(ip.purchase_price, 0) AS latest_purchase_price
		`).
		Joins("LEFT JOIN " + subqueryLatestPrice + " ON si.supplier_id = ip.supplier_id AND si.item_id = ip.item_id").
		Order("si.supplier_id ASC, si.item_id ASC").
		Scan(&list).Error; err != nil {
		return nil, errors.Wrap(err, "全仕入先取扱品目取得エラー")
	}

	return list, nil
}

func (r *supplierRepository) GetAllItemPrices() ([]model.ItemPrice, error) {
	var list []model.ItemPrice
	if err := r.db.Order("item_id ASC, supplier_id ASC, start_date DESC").Find(&list).Error; err != nil {
		return nil, errors.Wrap(err, "全単価履歴取得エラー")
	}
	return list, nil
}
