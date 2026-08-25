package server

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go01-community-notice/internal/config"
)

func TestPanickingRequestStillProducesAccessLog(t *testing.T) {
	var logs bytes.Buffer
	oldWriter := log.Writer()
	oldFlags := log.Flags()
	oldPrefix := log.Prefix()
	log.SetOutput(&logs)
	log.SetFlags(0)
	log.SetPrefix("")
	defer func() {
		log.SetOutput(oldWriter)
		log.SetFlags(oldFlags)
		log.SetPrefix(oldPrefix)
	}()

	srv := New(config.Config{}, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("notice rendering failed")
	}))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://community.local/api/notices/n_1", nil)
	srv.HTTPServer().Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("panic response status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	entry := logs.String()
	if !strings.Contains(entry, "GET /api/notices/n_1 500") {
		t.Fatalf("access log = %q, want method, path and recovered 500 status", entry)
	}
}