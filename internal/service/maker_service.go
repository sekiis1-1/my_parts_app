package service

import (
	"fmt"
	"my_parts_app/internal/model"
	"my_parts_app/internal/repository"
	"my_parts_app/internal/utils"
	"strconv"
	"strings"

	"github.com/cockroachdb/errors"
	"gorm.io/gorm"
)

type MakerService interface {
	UpsertMaker(maker *model.Maker) error
	GetAllMakers() ([]model.Maker, error)
	GenerateNextMakerID() (string, error)
	ValidateAndGetMakerName(rawName string) (string, error)
}

type makerService struct {
	repo repository.MakerRepository
}

func NewMakerService(repo repository.MakerRepository) MakerService {
	return &makerService{repo: repo}
}

// WithTx はトランザクションをバインドしたサービスを返します
func (s *makerService) WithTx(tx *gorm.DB) MakerService {
	if tx == nil {
		return s
	}
	if tc, ok := s.repo.(interface{ WithTx(*gorm.DB) repository.MakerRepository }); ok {
		return &makerService{repo: tc.WithTx(tx)}
	}
	return s
}

func (s *makerService) UpsertMaker(maker *model.Maker) error {
	// utils.TrimStrings を利用した一括トリミング
	utils.TrimStrings(&maker.MakerID, &maker.MakerName)

	if maker.MakerName == "" {
		return errors.New("メーカー名は必須です")
	}

	// メーカー名の記号やスペースを正規化
	maker.MakerName = utils.NormalizeSymbols(maker.MakerName)

	if maker.MakerID == "" {
		nextID, err := s.GenerateNextMakerID()
		if err != nil {
			return errors.Wrap(err, "メーカー採番エラー")
		}
		maker.MakerID = nextID
	} else {
		// IDが指定されている場合は半角英数字に正規化
		maker.MakerID = utils.NormalizeText(maker.MakerID)
	}
	existingMakers, err := s.repo.GetAllMakers()
	if err != nil {
		return errors.Wrap(err, "メーカー重複確認エラー")
	}
	targetNorm := utils.NormalizeCompanyName(maker.MakerName)
	if targetNorm != "" {
		for _, existing := range existingMakers {
			if existing.MakerID != maker.MakerID && utils.NormalizeCompanyName(existing.MakerName) == targetNorm {
				// 既存メーカーと重複している場合は既存レコードとして扱う
				maker.MakerID = existing.MakerID
				maker.MakerName = existing.MakerName
				break
			}
		}
	}
	if err := s.repo.UpsertMaker(maker); err != nil {
		return errors.Wrapf(err, "メーカー保存エラー (MakerID: %s)", maker.MakerID)
	}
	return nil
}

func (s *makerService) GetAllMakers() ([]model.Maker, error) {
	list, err := s.repo.GetAllMakers()
	if err != nil {
		return nil, errors.Wrap(err, "メーカー一覧取得エラー")
	}
	return list, nil
}

func (s *makerService) GenerateNextMakerID() (string, error) {
	makers, err := s.repo.GetAllMakers()
	if err != nil {
		return "", errors.Wrap(err, "採番用メーカー一覧取得エラー")
	}
	maxSeq := 0
	for _, m := range makers {
		if strings.HasPrefix(m.MakerID, "MKR-") {
			suffix := strings.TrimPrefix(m.MakerID, "MKR-")
			if seq, convErr := strconv.Atoi(suffix); convErr == nil && seq > maxSeq {
				maxSeq = seq
			}
		}
	}
	return fmt.Sprintf("MKR-%03d", maxSeq+1), nil
}

func (s *makerService) ValidateAndGetMakerName(rawName string) (string, error) {
	// 1. 前後空白除去と記号正規化（表示用の大文字・小文字・法人格は維持）
	utils.TrimStrings(&rawName)
	cleaned := utils.NormalizeSymbols(rawName)
	if cleaned == "" {
		return "", nil
	}

	// 2. 名称一致を検証（比較用キーは法人格除去・小文字化）
	targetNormalized := utils.NormalizeCompanyName(cleaned)

	makers, err := s.repo.GetAllMakers()
	if err != nil {
		return "", errors.Wrap(err, "メーカー検証用一覧取得エラー")
	}

	// 3. 一致するメーカーが存在する場合は、マスタ上の正式な maker_name を返却
	if targetNormalized != "" {
		for _, m := range makers {
			if utils.NormalizeCompanyName(m.MakerName) == targetNormalized {
				return m.MakerName, nil
			}
		}
	}

	// 4. 一致しない場合：新規メーカーとして自動追加登録し、その名称を返却
	nextID, err := s.GenerateNextMakerID()
	if err != nil {
		return "", errors.Wrap(err, "メーカー採番エラー")
	}

	newMaker := model.Maker{
		MakerID:   nextID,
		MakerName: cleaned,
	}

	if err := s.repo.UpsertMaker(&newMaker); err != nil {
		return "", errors.Wrapf(err, "新規メーカー自動登録エラー (MakerID: %s)", nextID)
	}

	return newMaker.MakerName, nil
}
