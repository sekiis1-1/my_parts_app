package handler

import (
	"log"
	"net/http"
)

// writeInternalServerError は500系エラー時にサーバー側ログへスタックトレース(%+v)を出力し、
// クライアントへは既存の仕様通り err.Error() のみを返却します。
func writeInternalServerError(w http.ResponseWriter, r *http.Request, err error) {
	method := ""
	path := ""
	if r != nil {
		method = r.Method
		if r.URL != nil {
			path = r.URL.Path
		}
	}
	log.Printf("[HTTP 500] %s %s\n%+v", method, path, err)
	http.Error(w, err.Error(), http.StatusInternalServerError)
}
