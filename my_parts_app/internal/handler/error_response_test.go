package handler

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cockroachdb/errors"
)

func TestWriteInternalServerError_LogsStackTraceWithoutExposingToClient(t *testing.T) {
	var logBuf bytes.Buffer
	origOutput := log.Writer()
	log.SetOutput(&logBuf)
	defer log.SetOutput(origOutput)

	rootErr := errors.New("DB接続失敗")
	wrappedErr := errors.Wrap(rootErr, "品目一覧取得エラー")

	req := httptest.NewRequest(http.MethodGet, "/api/items", nil)
	rec := httptest.NewRecorder()

	writeInternalServerError(rec, req, wrappedErr)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}

	body := strings.TrimSpace(rec.Body.String())
	if body != wrappedErr.Error() {
		t.Fatalf("expected client body %q, got %q", wrappedErr.Error(), body)
	}
	if strings.Contains(body, "error_response_test.go") || strings.Contains(body, "goroutine") {
		t.Fatalf("stack trace must not be exposed to client body: %q", body)
	}

	logged := logBuf.String()
	if !strings.Contains(logged, "[HTTP 500] GET /api/items") {
		t.Fatalf("expected request info in server log, got:\n%s", logged)
	}
	if !strings.Contains(logged, "error_response_test.go") {
		t.Fatalf("expected stack trace in server log, got:\n%s", logged)
	}
}
