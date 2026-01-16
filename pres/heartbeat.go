package pres

import (
	"net/http"
	"strings"
)

// Heartbeat 创建一个健康检查中间件
//
// 该中间件会拦截指定端点的 GET 和 HEAD 请求，
// 直接返回 "." 响应，而不会将请求传递给后续处理器。
// 这对于负载均衡器、容器编排系统（如 Kubernetes）
// 或监控系统的健康检查非常有用。
//
// 特性:
//   - 仅响应 GET 和 HEAD 方法
//   - 路径匹配不区分大小写
//   - 返回 200 OK 状态码
//   - 响应体为 "."
//   - Content-Type 为 "text/plain"
//   - 不会传递到后续处理器（直接返回）
//
// 参数:
//   - endpoint: 健康检查的路径，例如 "/health" 或 "/ping"
//
// 返回:
//   - 中间件函数
//
// 示例用法:
//
//	mux := h3.NewMux()
//	mux.Use(pres.Heartbeat("/health"))
//	mux.Use(pres.Heartbeat("/ping"))
//
//	// GET /health  -> 200 OK, body: "."
//	// HEAD /health -> 200 OK, no body
//	// POST /health -> 传递到后续处理器
//	// GET /api     -> 传递到后续处理器
//
// 常见端点名称:
//   - "/health" - Kubernetes 常用
//   - "/healthz" - Kubernetes 风格
//   - "/ping" - 简单检查
//   - "/ready" - 就绪检查
//   - "/live" - 存活检查
func Heartbeat(endpoint string) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 检查是否为健康检查请求：
			// 1. 方法必须是 GET 或 HEAD
			// 2. 路径必须匹配指定的 endpoint（不区分大小写）
			if (r.Method == "GET" || r.Method == "HEAD") && strings.EqualFold(r.URL.Path, endpoint) {
				w.Header().Set("Content-Type", "text/plain")
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(".")) //nolint:errcheck
				return
			}

			// 不是健康检查请求，传递给下一个处理器
			h.ServeHTTP(w, r)
		})
	}
}
