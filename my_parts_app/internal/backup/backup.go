package backup

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"my_parts_app/internal/config"

	"gorm.io/gorm"
)

type BackupManager struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewBackupManager(db *gorm.DB, cfg *config.Config) *BackupManager {
	return &BackupManager{db: db, cfg: cfg}
}

// Start バックアップの定期実行タスクを開始 (ゴルーチン)
func (m *BackupManager) Start() {
	if m.cfg.BackupIntervalHours <= 0 {
		return
	}

	ticker := time.NewTicker(time.Duration(m.cfg.BackupIntervalHours) * time.Hour)
	go func() {
		// 起動時に初回バックアップを実行
		m.ExecuteBackup()

		for range ticker.C {
			m.ExecuteBackup()
		}
	}()
}

// ExecuteBackup バックアップの実行および世代管理
func (m *BackupManager) ExecuteBackup() {
	if err := os.MkdirAll(m.cfg.BackupDir, 0755); err != nil {
		log.Printf("[Backup Error] バックアップディレクトリ作成失敗: %v\n", err)
		return
	}

	timestamp := time.Now().Format("20060102_150405")
	backupFileName := fmt.Sprintf("backup_%s.sqlite", timestamp)
	backupPath := filepath.Join(m.cfg.BackupDir, backupFileName)

	// SQLite VACUUM INTO によるオンラインバックアップ
	query := fmt.Sprintf("VACUUM INTO '%s'", backupPath)

	// ★ GORM での Exec 実行判定 (.Error を使用)
	if err := m.db.Exec(query).Error; err != nil {
		log.Printf("[Backup Error] VACUUM INTO 実行失敗: %v\n", err)
		return
	}
	log.Printf("[Backup Success] バックアップを作成しました: %s\n", backupPath)

	// 古いバックアップファイルの削除 (世代管理)
	m.cleanOldBackups()
}

func (m *BackupManager) cleanOldBackups() {
	if m.cfg.BackupRetentionDays <= 0 {
		return
	}

	files, err := os.ReadDir(m.cfg.BackupDir)
	if err != nil {
		log.Printf("[Backup Error] バックアップディレクトリ参照失敗: %v\n", err)
		return
	}

	threshold := time.Now().AddDate(0, 0, -m.cfg.BackupRetentionDays)

	for _, file := range files {
		if file.IsDir() {
			continue
		}
		info, err := file.Info()
		if err != nil {
			continue
		}

		if info.ModTime().Before(threshold) {
			filePath := filepath.Join(m.cfg.BackupDir, file.Name())
			if err := os.Remove(filePath); err == nil {
				log.Printf("[Backup Clean] 保持期限切れバックアップを削除しました: %s\n", filePath)
			}
		}
	}
}
