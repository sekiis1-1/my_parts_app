package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Port                int    `json:"port"`
	DBPath              string `json:"db_path"`
	LogPath             string `json:"log_path"`
	BackupIntervalHours int    `json:"backup_interval_hours"` // バックアップ間隔（時間）
	BackupRetentionDays int    `json:"backup_retention_days"` // 保持日数
	BackupDir           string `json:"backup_dir"`            // 保存先ディレクトリ
}

// LoadConfig は config.json を読み込みます。存在しない場合はデフォルト値を返します
func LoadConfig(path string) (*Config, error) {
	// デフォルト値
	cfg := &Config{
		Port:                8080,
		DBPath:              "database.sqlite",
		LogPath:             "logs/database.log",
		BackupIntervalHours: 24,          //
		BackupRetentionDays: 30,          //
		BackupDir:           "./backups", //
	}

	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil // ファイルがなければデフォルト値を採用
		}
		// ファイルが無い場合はデフォルト値のまま進める
		return cfg, nil
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
