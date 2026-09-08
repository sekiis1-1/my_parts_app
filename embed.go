package my_parts_app

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed frontend/dist/*
var staticFiles embed.FS

// GetFileSystem は embed.FS から frontend/dist のサブフォルダを取り出して http.FileSystem に変換します
func GetFileSystem() http.FileSystem {
	// frontend/dist 以下のディレクトリをルートとして扱う設定
	fsys, err := fs.Sub(staticFiles, "frontend/dist")
	if err != nil {
		panic(err)
	}
	return http.FS(fsys)
}
