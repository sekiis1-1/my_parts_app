package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Port                int    `json:"port"`
	DBPath              string `json:"db_path"`
	BackupIntervalHours int    `json:"backup_interval_hours"` // ★追加: バックアップ間隔（時間）
	RetentionDays       int    `json:"retention_days"`        // ★追加: 保持日数
	BackupDir           string `json:"backup_dir"`            // ★追加: 保存先ディレクトリ
}

// LoadConfig は config.json を読み込みます。存在しない場合はデフォルト値を返します
func LoadConfig(path string) (*Config, error) {
	// デフォルト値
	cfg := &Config{
		Port:                8080,
		DBPath:              "database.sqlite",
		BackupIntervalHours: 24,          // ★追加
		RetentionDays:       30,          // ★追加
		BackupDir:           "./backups", // ★追加
	}

	file, err := os.Open(path)
	if err != nil {
		// ファイルが無い場合はデフォルト値のまま進める
		return cfg, nil
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
