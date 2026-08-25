package middleware

import (
	"net/http"
	"time"

	"go01-community-notice/internal/respond"
)

// statusRecorder 捕获响应状态码与字节数，用于日志。
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func newStatusRecorder(w http.ResponseWriter) *statusRecorder {
	return &statusRecorder{ResponseWriter: w, status: http.StatusOK}
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// LogFunc 标准库 log.Printf 风格的日志函数类型。
type LogFunc func(format string, args ...any)

// Logger 请求日志中间件。记录方法、路径、状态码、耗时、字节数。
// 日志写入放在 defer 中：即便下游 panic（被外层 Recover 恢复）也能记录访问日志，
// 确保已恢复的 panic 请求仍留下包含最终状态码的完整访问日志。
func Logger(logf LogFunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := newStatusRecorder(w)
			defer func() {
				if logf != nil {
					logf("%s %s %d %dB %s", r.Method, r.URL.RequestURI(), rec.status, rec.bytes, time.Since(start))
				}
			}()
			next.ServeHTTP(rec, r)
		})
	}
}

// Recover 捕获 panic，返回 500，避免进程崩溃。
func Recover() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					respond.Error(w, http.StatusInternalServerError, "internal_error", "服务器内部错误")
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// Chain 把多个中间件按从外到内的顺序串联。fns[0] 最外层。
func Chain(fns ...func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		for i := len(fns) - 1; i >= 0; i-- {
			if fns[i] == nil {
				continue
			}
			h = fns[i](h)
		}
		return h
	}
}
