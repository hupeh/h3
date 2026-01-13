package pres

import (
	"fmt"
	"log"
	"net/http"

	"github.com/hupeh/h3"
)

// DefaultRecoverConfig 默认的 panic 恢复配置
//
// 默认行为:
//   - 不跳过任何请求（处理所有 panic）
//   - 如果响应未提交，返回 JSON 错误响应
//   - 如果响应已提交，只记录错误日志
var DefaultRecoverConfig = RecoverConfig{
	Skipper:     DefaultSkipper,
	HandleError: handleRecoverError,
}

func handleRecoverError(w http.ResponseWriter, r *http.Request, err error) {
	if rw, ok := w.(h3.Response); ok {
		if rw.Written() {
			// 响应已提交，无法修改状态码，只能记录错误
			log.Printf("panic after response committed: error=%v method=%s path=%s remote_addr=%s",
				err, r.Method, r.URL.Path, r.RemoteAddr)
		} else {
			// 响应未提交，可以返回错误响应
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	} else {
		// 无法知道是否提交，我们也进行错误响应
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// RecoverConfig panic 恢复中间件配置
type RecoverConfig struct {
	// Skipper 决定是否跳过恢复处理
	// 返回 true 表示跳过，panic 会继续传播
	Skipper func(*http.Request) bool

	// HandleError 自定义错误处理函数
	// 在捕获 panic 后调用，用于记录日志或返回错误响应
	HandleError func(w http.ResponseWriter, r *http.Request, err error)
}

// Recoverer 创建 panic 恢复中间件（使用默认配置）
//
// 此中间件捕获处理器中的 panic，防止程序崩溃，
// 并尝试返回友好的错误响应。
//
// 特性:
//   - 捕获所有 panic（除了 http.ErrAbortHandler）
//   - 自动判断响应是否已提交
//   - 如果响应未提交，返回 JSON 错误响应（500 Internal Server Error）
//   - 如果响应已提交，记录错误日志
//
// 示例用法:
//
//	mux := h3.NewMux()
//	mux.Use(pres.Recoverer())
//
//	mux.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) {
//		panic("something went wrong")
//	})
func Recoverer() func(next http.Handler) http.Handler {
	return RecoverWithConfig(DefaultRecoverConfig)
}

// RecoverWithConfig 创建带自定义配置的 panic 恢复中间件
//
// 允许自定义 Skipper 和错误处理逻辑。
//
// 参数:
//   - config: 恢复配置
//
// 返回:
//   - 中间件函数
//
// 示例用法:
//
//	// 自定义错误处理
//	config := pres.RecoverConfig{
//		HandleError: func(w http.ResponseWriter, r *http.Request, err error) {
//			log.Printf("Panic: %v", err)
//			http.Error(w, "Internal Server Error", 500)
//		},
//	}
//	mux.Use(pres.RecoverWithConfig(config))

func RecoverWithConfig(config RecoverConfig) func(next http.Handler) http.Handler {
	if config.Skipper == nil {
		config.Skipper = DefaultRecoverConfig.Skipper
	}

	if config.HandleError == nil {
		config.HandleError = DefaultRecoverConfig.HandleError
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if config.Skipper(r) {
				next.ServeHTTP(w, r)
				return
			}

			wrapped := h3.NewResponse(w)

			defer func() {
				if x := recover(); x != nil {
					if x == http.ErrAbortHandler {
						panic(x)
					}
					err, ok := x.(error)
					if !ok {
						err = fmt.Errorf("%v", x)
					}
					config.HandleError(wrapped, r, err)
				}
			}()

			next.ServeHTTP(wrapped, r)
		})
	}
}
