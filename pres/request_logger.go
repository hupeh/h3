package pres

import (
	"log"
	"net/http"
	"time"

	"github.com/hupeh/h3"
)

var DefaultRequestLoggerConfig = RequestLoggerConfig{
	Skiper: func(r *http.Request) bool {
		return r.Method == http.MethodOptions
	},
	Now: func() time.Time {
		return time.Now()
	},
	LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
		if rw, ok := w.(h3.Response); ok {
			log.Printf("%s %s %d %s", r.Method, r.URL.Path, rw.Status(), time.Since(start))
		} else {
			log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
		}
	},
}

// RequestLoggerConfig 请求日志中间件的配置
//
// 允许自定义时间获取函数和日志输出格式。
type RequestLoggerConfig struct {
	Skiper func(*http.Request) bool

	// Now 返回当前时间，用于计算请求耗时
	// 如果为 nil，使用 time.Now
	Now func() time.Time

	// LogFunc 自定义日志记录函数
	// 参数：ResponseWriter（用于获取状态码）、请求对象、请求开始时间
	// 如果为 nil，使用默认格式："{method} {path} {status} {duration}"
	LogFunc func(w http.ResponseWriter, r *http.Request, start time.Time)
}

// RequestLogger 创建请求日志中间件
//
// 使用默认配置记录每个请求的方法、路径、状态码和耗时。
//
// 默认日志格式：
//
//	GET /users/123 200 15.2ms
//
// 示例用法：
//
//	mux := h3.NewMux()
//	mux.Use(h3.RequestLogger())
func RequestLogger() func(http.Handler) http.Handler {
	return RequestLoggerWithConfig(RequestLoggerConfig{})
}

// RequestLoggerWithConfig 创建带自定义配置的请求日志中间件
//
// 通过配置可以自定义时间获取和日志输出格式。
//
// 示例用法：
//
//	// 自定义日志格式
//	config := h3.RequestLoggerConfig{
//		LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
//			if rw, ok := w.(*h3.Response); ok {
//				log.Printf("[%s] %s - %d (%v)",
//					r.Method, r.URL.Path, rw.Status(), time.Since(start))
//			}
//		},
//	}
//	mux.Use(h3.RequestLoggerWithConfig(config))
//
//	// 用于测试：使用固定时间
//	testConfig := h3.RequestLoggerConfig{
//		Now: func() time.Time {
//			return time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
//		},
//	}
//	mux.Use(h3.RequestLoggerWithConfig(testConfig))
func RequestLoggerWithConfig(config RequestLoggerConfig) func(http.Handler) http.Handler {
	if config.Skiper == nil {
		config.Skiper = DefaultRequestLoggerConfig.Skiper
	}
	if config.Now == nil {
		config.Now = DefaultRequestLoggerConfig.Now
	}
	if config.LogFunc == nil {
		config.LogFunc = DefaultRequestLoggerConfig.LogFunc
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 检查是否跳过日志
			if config.Skiper(r) {
				next.ServeHTTP(w, r)
				return
			}

			// 记录请求开始时间
			start := config.Now()

			// 创建包装的 ResponseWriter 来捕获状态码
			wrapped := h3.NewResponse(w)

			// 调用下一个处理器
			next.ServeHTTP(wrapped, r)

			// 请求处理完成后，输出日志
			config.LogFunc(wrapped, r, start)
		})
	}
}
