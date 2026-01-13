package pres

import (
	"context"
	"net/http"
	"time"
)

// Timeout 创建一个请求超时中间件
//
// 该中间件为每个请求设置超时限制。如果请求处理时间超过指定的 timeout，
// context 会被取消，并且（如果响应尚未提交）会返回 504 Gateway Timeout。
//
// 工作原理:
//  1. 使用 context.WithTimeout 为请求创建带超时的 context
//  2. 将新的 context 附加到请求上
//  3. 调用下游处理器
//  4. 请求完成后，检查是否超时
//  5. 如果超时且响应未提交，返回 504 状态码
//
// 重要说明:
//   - 超时后 context 会被取消，但处理器可能仍在运行
//   - 处理器应该检查 context.Done() 以支持优雅取消
//   - 如果响应已经提交（WriteHeader 或 Write 被调用），无法修改状态码
//   - timeout <= 0 会立即超时（不建议使用）
//
// 参数:
//   - timeout: 请求的最大执行时间
//
// 返回:
//   - 中间件函数
//
// 示例用法:
//
//	// 基本用法
//	mux := h3.NewMux()
//	mux.Use(pres.Timeout(5 * time.Second))
//
//	// 处理器中检查 context 取消
//	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
//		select {
//		case <-time.After(10 * time.Second):
//			w.Write([]byte("done")) // 不会执行，因为超时
//		case <-r.Context().Done():
//			// 请求超时或被取消
//			return
//		}
//	})
//
//	// 不同路由使用不同超时
//	apiMux := h3.NewMux()
//	apiMux.Use(pres.Timeout(3 * time.Second))
//
//	uploadMux := h3.NewMux()
//	uploadMux.Use(pres.Timeout(30 * time.Second))
//
// 常见超时设置:
//   - API 请求: 5-30 秒
//   - 文件上传: 60-300 秒
//   - 长轮询: 30-60 秒
//   - 流式响应: 根据需求设置或不设置超时
//
// 注意事项:
//   - 超时不会强制终止 goroutine，只是取消 context
//   - 数据库查询、HTTP 请求等应使用带 context 的 API
//   - 如果处理器忽略 context，可能会继续运行
func Timeout(timeout time.Duration) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 创建带超时的 context
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer func() {
				// 总是调用 cancel 以释放资源
				cancel()

				// 检查是否超时
				if ctx.Err() == context.DeadlineExceeded {
					// 尝试设置超时状态码
					// 注意：如果响应已提交，这会被忽略
					w.WriteHeader(http.StatusGatewayTimeout)
				}
			}()

			// 使用带超时的 context 替换请求的 context
			r = r.WithContext(ctx)

			// 调用下游处理器
			next.ServeHTTP(w, r)
		})
	}
}
