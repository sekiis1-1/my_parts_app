package logger

import (
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/cockroachdb/errors"
	"gopkg.in/natefinch/lumberjack.v2"
)

var logWriter io.Writer = os.Stdout

func InitLogger(logPath string) error {
	dir := filepath.Dir(logPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return errors.Wrapf(err, "ログディレクトリの作成に失敗しました (dir: %s)", dir)
	}

	// Lumberjack によるログローテーション設定
	fileLogger := &lumberjack.Logger{
		Filename:   logPath, // ログファイルパス（例: logs/database.log）
		MaxSize:    10,      // 1ファイルあたり最大 10MB
		MaxBackups: 5,       // 保持する旧ログファイルの最大数
		MaxAge:     30,      // 保持日数（30日）
		Compress:   true,    // 古いログを gzip 圧縮する
	}

	// コンソール出力とローテーションログファイルへ同時に出力
	multiWriter := io.MultiWriter(os.Stdout, fileLogger)
	logWriter = multiWriter

	log.SetOutput(multiWriter)
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds | log.Lshortfile)

	return nil
}

// Writer はコンソールとログファイルの両方へ出力する io.Writer を返します
func Writer() io.Writer {
	return logWriter
}
