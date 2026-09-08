package backup

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"my_parts_app/internal/config"
)

// StartPeriodicBackup はバックグラウンドで定期バックアップを開始します
func StartPeriodicBackup(db *sql.DB, cfg *config.Config) {
	if cfg.BackupIntervalHours <= 0 {
		return
	}

	// 「go func()」により非同期（ゴルーチン）でバックグラウンド実行開始
	go func() {
		// 1. 起動時に初回バックアップを即時実行
		if err := performBackup(db, cfg.BackupDir, cfg.RetentionDays); err != nil {
			log.Printf("[バックアップエラー] %v", err)
		}

		// 2. 指定時間ごとに発火するタイマー（Ticker）を設定
		ticker := time.NewTicker(time.Duration(cfg.BackupIntervalHours) * time.Hour)
		defer ticker.Stop()

		for range ticker.C {
			log.Println("[バックアップ] 定期バックアップ処理を開始します...")
			if err := performBackup(db, cfg.BackupDir, cfg.RetentionDays); err != nil {
				log.Printf("[バックアップエラー] %v", err)
			}
		}
	}()
}

// バックアップ実行と世代管理クリーンアップ
func performBackup(db *sql.DB, backupDir string, retentionDays int) error {
	// 保存先フォルダの自動生成
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return fmt.Errorf("バックアップフォルダ作成失敗: %w", err)
	}

	// backup_YYYYMMDD_HHMMSS.sqlite 形式でファイル名を作成
	timestamp := time.Now().Format("20060102_150405")
	fileName := fmt.Sprintf("backup_%s.sqlite", timestamp)
	filePath := filepath.Join(backupDir, fileName)

	// SQLiteの安全なホットバックアップ SQL を実行
	query := fmt.Sprintf("VACUUM INTO '%s';", filePath)
	if _, err := db.Exec(query); err != nil {
		return fmt.Errorf("VACUUM INTO 実行失敗: %w", err)
	}
	log.Printf("[バックアップ成功] %s", filePath)

	// 古い世代のファイルを自動削除
	if retentionDays > 0 {
		cleanupOldBackups(backupDir, retentionDays)
	}

	return nil
}

// 保持期間（retentionDays）を超えたバックアップファイルを削除
func cleanupOldBackups(backupDir string, retentionDays int) {
	files, err := os.ReadDir(backupDir)
	if err != nil {
		log.Printf("[バックアップクリーンアップエラー] %v", err)
		return
	}

	// 削除の基準日時（現在時刻 minus 保持日数）
	cutoff := time.Now().AddDate(0, 0, -retentionDays)

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		info, err := file.Info()
		if err != nil {
			continue
		}

		// ファイルの更新日時が基準日時より古い場合削除
		if info.ModTime().Before(cutoff) {
			removePath := filepath.Join(backupDir, file.Name())
			if err := os.Remove(removePath); err == nil {
				log.Printf("[バックアップ削除] 保持期限切れのため削除: %s", file.Name())
			}
		}
	}
}
