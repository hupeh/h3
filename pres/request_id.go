package pres

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
)

// requestIDKey 是在 context 中存储 Request ID 的键
var requestIDKey = contextKey{"request_id"}

// HeaderRequestID 是 Request ID 的 HTTP 头名称
const HeaderRequestID = "X-Request-ID"

// prefix 是 Request ID 的前缀，格式为 "hostname/random"
// 用于标识生成 ID 的机器和进程实例
var prefix string

// reqid 是原子递增的请求计数器
// 用于生成唯一的 Request ID 序列号
var reqid atomic.Uint64

// init 初始化 Request ID 前缀
//
// 前缀格式: "hostname/random"
// - hostname: 主机名，如果获取失败则使用 "localhost"
// - random: 10 位随机字符串（base64 编码，移除 +/ 字符）
//
// 这样可以确保：
// - 不同机器生成的 ID 不冲突（hostname 不同）
// - 同一机器的不同进程实例生成的 ID 不冲突（random 不同）
// - 同一进程内的请求 ID 不冲突（使用原子计数器）
func init() {
	hostname, err := os.Hostname()
	if hostname == "" || err != nil {
		hostname = "localhost"
	}

	// 生成随机字符串作为进程实例标识
	var buf [12]byte
	var b64 string
	for len(b64) < 10 {
		rand.Read(buf[:]) //nolint:errcheck
		b64 = base64.StdEncoding.EncodeToString(buf[:])
		// 移除 base64 中的特殊字符 +/，使 ID 更 URL 友好
		b64 = strings.NewReplacer("+", "", "/", "").Replace(b64)
	}

	prefix = fmt.Sprintf("%s/%s", hostname, b64[0:10])
}

// RequestID 是一个中间件，为每个请求生成或读取唯一的 Request ID
//
// Request ID 用于跟踪和关联请求在分布式系统中的处理流程，
// 便于日志查询、问题排查和性能分析。
//
// 工作流程:
//  1. 检查请求头中是否已有 X-Request-ID
//  2. 如果有，直接使用该 ID（支持跨服务传递）
//  3. 如果没有，生成新 ID，格式: "hostname/random-NNNNNN"
//  4. 将 Request ID 存入 context（通过 HeaderRequestID 键）
//  5. 请求处理完成后，响应头不会自动包含 Request ID
//
// Request ID 格式:
//   - 自动生成: "hostname/random-NNNNNN"
//   - hostname: 主机名
//   - random: 10 位随机字符串（进程实例标识）
//   - NNNNNN: 6 位十进制序列号（从 1 开始递增）
//   - 外部传入: 任意字符串（透明传递）
//
// 示例用法:
//
//	// 基本用法
//	mux := h3.NewMux()
//	mux.Use(pres.RequestID())
//
//	// 在处理器中获取 Request ID
//	mux.HandleFunc("GET /api", func(w http.ResponseWriter, r *http.Request) {
//		requestID := pres.GetRequestID(r.Context())
//		log.Printf("Processing request: %s", requestID)
//		w.Write([]byte("OK"))
//	})
//
//	// 将 Request ID 传递给其他服务
//	mux.HandleFunc("GET /proxy", func(w http.ResponseWriter, r *http.Request) {
//		requestID := pres.GetRequestID(r.Context())
//		req, _ := http.NewRequest("GET", "http://api.example.com", nil)
//		req.Header.Set(pres.HeaderRequestID, requestID)
//		// ... 发送请求
//	})
//
// 注意事项:
//   - Request ID 存储在 context 中，需要通过 GetRequestID 获取
//   - 中间件不会自动将 Request ID 写入响应头
//   - 如需在响应头中返回 Request ID，需手动设置
func RequestID() func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// 尝试从请求头获取 Request ID
			requestID := r.Header.Get(HeaderRequestID)
			if requestID == "" {
				// 生成新的 Request ID
				myid := reqid.Add(1)
				requestID = fmt.Sprintf("%s-%06d", prefix, myid)
			}

			// 将 Request ID 存入 context
			ctx = context.WithValue(ctx, HeaderRequestID, requestID) //nolint:staticcheck // SA1029: production code uses string key

			// 继续处理请求
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// WithRequestID 将 Request ID 存储到 context 中
//
// 注意: 此函数使用 requestIDKey 作为键，而 RequestID 中间件使用 HeaderRequestID 作为键。
// 建议直接使用 RequestID 中间件，而不是手动调用此函数。
//
// 参数:
//   - ctx: 父 context
//   - requestID: 要存储的 Request ID
//
// 返回:
//   - 包含 Request ID 的新 context
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// GetRequestID 从 context 中获取 Request ID
//
// 此函数从 context 中提取 Request ID，用于日志记录、追踪等场景。
//
// 参数:
//   - ctx: 包含 Request ID 的 context
//
// 返回:
//   - Request ID 字符串，如果不存在则返回空字符串
//
// 示例:
//
//	func handler(w http.ResponseWriter, r *http.Request) {
//		requestID := pres.GetRequestID(r.Context())
//		log.Printf("[%s] Processing request", requestID)
//	}
func GetRequestID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	// 从 context 中获取 Request ID（使用 HeaderRequestID 作为键）
	if reqID, ok := ctx.Value(HeaderRequestID).(string); ok {
		return reqID
	}
	return ""
}

// NextRequestID 返回下一个 Request ID 序列号
//
// 此函数返回原子递增的计数器值，主要用于测试或特殊场景。
// 一般情况下不需要直接调用此函数，RequestID 中间件会自动管理序列号。
//
// 返回:
//   - 下一个请求序列号（从 1 开始）
//
// 注意:
//   - 此函数是线程安全的
//   - 序列号会持续递增，不会重置
func NextRequestID() uint64 {
	return reqid.Add(1)
}
