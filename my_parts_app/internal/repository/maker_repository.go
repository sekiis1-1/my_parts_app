package repository

import (
	"errors"
	"my_parts_app/internal/model"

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
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "maker_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"maker_name"}),
	}).Create(m).Error
}

func (r *makerRepository) GetAllMakers() ([]model.Maker, error) {
	var list []model.Maker
	err := r.db.Order("maker_id ASC").Find(&list).Error
	return list, err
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
		return nil, err
	}
	return &m, nil
}
