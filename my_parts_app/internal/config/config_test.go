package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfig_NotExistReturnsDefaults(t *testing.T) {
	missingPath := filepath.Join(t.TempDir(), "missing.json")
	cfg, err := LoadConfig(missingPath)
	if err != nil {
		t.Fatalf("expected nil error for missing config, got %+v", err)
	}
	if cfg == nil || cfg.Port != 8080 {
		t.Fatalf("expected default config with Port=8080, got %+v", cfg)
	}
}

func TestLoadConfig_OpenErrorOtherThanNotExistReturnsWrappedError(t *testing.T) {
	// ディレクトリを指定して os.Open / Decode で NotExist 以外のエラーを発生させる
	dirPath := t.TempDir()
	_, err := LoadConfig(dirPath)
	if err == nil {
		t.Fatalf("expected error when opening directory as config file, got nil")
	}
	if os.IsNotExist(err) {
		t.Fatalf("expected non-NotExist error, got %v", err)
	}
	if !strings.Contains(err.Error(), "設定ファイル") {
		t.Fatalf("expected contextual error message, got %q", err.Error())
	}
	detailed := fmt.Sprintf("%+v", err)
	if !strings.Contains(detailed, "config.go") {
		t.Fatalf("expected stack trace with config.go in %%+v, got:\n%s", detailed)
	}
}

func TestLoadConfig_InvalidJSONReturnsWrappedError(t *testing.T) {
	badFile := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(badFile, []byte("{invalid json"), 0644); err != nil {
		t.Fatalf("failed to write temp bad json: %v", err)
	}
	_, err := LoadConfig(badFile)
	if err == nil {
		t.Fatalf("expected error for invalid json, got nil")
	}
	if !strings.Contains(err.Error(), "設定ファイルのJSONデコードに失敗しました") {
		t.Fatalf("unexpected error message: %v", err)
	}
	detailed := fmt.Sprintf("%+v", err)
	if !strings.Contains(detailed, "config.go") {
		t.Fatalf("expected stack trace with config.go in %%+v, got:\n%s", detailed)
	}
}
