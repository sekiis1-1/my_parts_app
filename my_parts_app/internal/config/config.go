package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Port   int    `json:"port"`
	DBPath string `json:"db_path"`
}

// LoadConfig は config.json を読み込みます。存在しない場合はデフォルト値を返します
func LoadConfig(path string) (*Config, error) {
	// デフォルト値
	cfg := &Config{
		Port:   8080,
		DBPath: "database.sqlite",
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
