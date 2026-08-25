package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestLoggerRecordsRecoveredPanicAs500 验证修复：
// 下游 handler panic 时，Recover 恢复后返回 500，
// 外层 Logger 仍须记录包含最终 500 状态码的完整访问日志。
func TestLoggerRecordsRecoveredPanicAs500(t *testing.T) {
	var logged bool
	var logLine string
	logf := func(format string, args ...any) {
		logged = true
		logLine = fmt.Sprintf(format, args...)
	}

	// 业务 handler 直接 panic，模拟线上接口异常。
	boom := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})

	// 由外到内：Logger -> Recover -> CORS -> boom。
	// 等价于 server.New 装配的全局中间件顺序。
	h := Chain(
		Logger(logf),
		Recover(),
	)(boom)

	req := httptest.NewRequest(http.MethodPost, "/api/notices", strings.NewReader("{}"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	// 客户端收到 500。
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from recovered panic, got %d", rec.Code)
	}

	// 关键断言：访问日志必须被记录。
	if !logged {
		t.Fatal("expected access log for recovered panic, got none")
	}

	// 日志应包含方法、路径与最终 500 状态码。
	// 形如 "POST /api/notices 500 NB s"。
	if !strings.Contains(logLine, "POST") {
		t.Errorf("log line missing method: %q", logLine)
	}
	if !strings.Contains(logLine, "/api/notices") {
		t.Errorf("log line missing path: %q", logLine)
	}
	if !strings.Contains(logLine, "500") {
		t.Errorf("log line missing final 500 status: %q", logLine)
	}
}

// TestLoggerRecordsNormalRequest 确保常规请求仍被正常记录，状态码正确。
func TestLoggerRecordsNormalRequest(t *testing.T) {
	var logLine string
	logf := func(format string, args ...any) {
		logLine = fmt.Sprintf(format, args...)
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	h := Chain(Logger(logf), Recover())(next)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	if logLine == "" {
		t.Fatal("expected access log for normal request")
	}
	if !strings.Contains(logLine, "201") {
		t.Errorf("log line missing 201 status: %q", logLine)
	}
}
