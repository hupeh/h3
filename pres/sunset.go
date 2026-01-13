package pres

import (
	"net/http"
	"time"
)

// Sunset 创建一个 API 弃用/下线通知中间件
//
// 该中间件实现了 RFC 8594 规范，用于通知客户端 API 端点即将弃用或下线。
// 它会在响应头中添加 Sunset 和 Deprecation 字段，以及可选的 Link 字段
// 指向替代方案或迁移文档。
//
// HTTP 响应头说明:
//   - Sunset: API 下线的日期时间（RFC 1123 格式）
//   - Deprecation: API 弃用的日期时间（与 Sunset 相同）
//   - Link: 指向替代 API、迁移指南或公告的链接（可多个）
//
// 参数:
//   - sunsetAt: API 下线的时间点
//     如果是零值（time.Time{}），则不添加任何头部
//   - links: 可选的 Link 头部值，格式为 RFC 8288
//     例如: `<https://api.example.com/v2>; rel="successor-version"`
//
// 返回:
//   - 中间件函数
//
// RFC 8594 规范:
//
//	参考: https://www.rfc-editor.org/rfc/rfc8594.html
//
// Link 头部格式 (RFC 8288):
//   - <URL>; rel="successor-version" - 指向新版本
//   - <URL>; rel="alternate" - 指向替代方案
//   - <URL>; rel="deprecation" - 指向弃用说明文档
//
// 示例用法:
//
//	// 基本用法：设置 API 下线时间
//	sunsetTime := time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC)
//	mux := h3.NewMux()
//	mux.Use(pres.Sunset(sunsetTime))
//
//	// 带迁移链接：指向新版本 API
//	mux.Use(pres.Sunset(
//		sunsetTime,
//		`<https://api.example.com/v2>; rel="successor-version"`,
//	))
//
//	// 多个链接：新版本 + 迁移文档
//	mux.Use(pres.Sunset(
//		sunsetTime,
//		`<https://api.example.com/v2>; rel="successor-version"`,
//		`<https://docs.example.com/migration>; rel="deprecation"`,
//	))
//
//	// 仅对特定路由应用
//	v1Router := h3.NewMux()
//	v1Router.Use(pres.Sunset(sunsetTime))
//	mainMux.Mount("/v1", v1Router)
//
//	// 不设置 Sunset（传递零值时间）
//	mux.Use(pres.Sunset(time.Time{})) // 不会添加任何头部
//
// 客户端响应示例:
//
//	HTTP/1.1 200 OK
//	Sunset: Wed, 31 Dec 2025 23:59:59 GMT
//	Deprecation: Wed, 31 Dec 2025 23:59:59 GMT
//	Link: <https://api.example.com/v2>; rel="successor-version"
//	Link: <https://docs.example.com/migration>; rel="deprecation"
//	Content-Type: application/json
//
// 最佳实践:
//   - 提前至少 6 个月通知客户端（具体根据 SLA 确定）
//   - 使用 Link 头部提供清晰的迁移路径
//   - 在文档中说明 Sunset 和 Deprecation 的含义
//   - 考虑使用 Warning 头部提供额外信息（非 RFC 8594 标准）
//   - 监控旧 API 的使用情况，确保客户端已迁移
//
// 注意事项:
//   - Sunset 和 Deprecation 使用相同的时间（符合常见实践）
//   - 时间格式使用 HTTP 标准格式（RFC 1123）
//   - 零值时间不会添加任何头部，避免误导客户端
//   - Link 头部可以有多个，通过 Add 方法添加
func Sunset(sunsetAt time.Time, links ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 只有在 sunsetAt 不是零值时才添加头部
			if !sunsetAt.IsZero() {
				// 设置 Sunset 头部：API 下线时间
				w.Header().Set("Sunset", sunsetAt.Format(http.TimeFormat))

				// 设置 Deprecation 头部：API 弃用时间（与 Sunset 相同）
				w.Header().Set("Deprecation", sunsetAt.Format(http.TimeFormat))

				// 添加 Link 头部：指向替代方案或文档
				for _, link := range links {
					w.Header().Add("Link", link)
				}
			}

			// 继续处理请求
			next.ServeHTTP(w, r)
		})
	}
}
