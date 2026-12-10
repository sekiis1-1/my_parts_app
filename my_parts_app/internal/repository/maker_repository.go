package repository

import (
	"my_parts_app/internal/model"

	"github.com/cockroachdb/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MakerRepository interface {
	UpsertMaker(maker *model.Maker) error
	GetAllMakers() ([]model.Maker, error)
	GetMakerByName(name string) (*model.Maker, error)
}

type makerRepository struct {
	db *gorm.DB
}

func NewMakerRepository(db *gorm.DB) MakerRepository {
	return &makerRepository{db: db}
}

// WithTx は指定されたトランザクションをバインドしたリポジトリを返します
func (r *makerRepository) WithTx(tx *gorm.DB) MakerRepository {
	if tx == nil {
		return r
	}
	return &makerRepository{db: tx}
}

func (r *makerRepository) UpsertMaker(m *model.Maker) error {
	if err := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "maker_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"maker_name"}),
	}).Create(m).Error; err != nil {
		return errors.Wrapf(err, "メーカー登録・更新エラー (MakerID: %s)", m.MakerID)
	}
	return nil
}

func (r *makerRepository) GetAllMakers() ([]model.Maker, error) {
	var list []model.Maker
	if err := r.db.Order("maker_id ASC").Find(&list).Error; err != nil {
		return nil, errors.Wrap(err, "全メーカー取得エラー")
	}
	return list, nil
}

func (r *makerRepository) GetMakerByName(name string) (*model.Maker, error) {
	if name == "" {
		return nil, nil
	}
	var m model.Maker
	err := r.db.Where("maker_name = ?", name).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrapf(err, "メーカー取得エラー (MakerName: %s)", name)
	}
	return &m, nil
}
