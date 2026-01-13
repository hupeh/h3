package h3

import (
	"bufio"
	"errors"
	"log"
	"net"
	"net/http"
)

// Response 扩展了 http.ResponseWriter，添加了状态捕获和连接控制功能
//
// Response 包装 http.ResponseWriter 以捕获响应状态信息。
// 它记录响应的状态码、写入字节数和提交状态，这对于日志记录、
// 指标收集和错误处理中间件特别有用。
//
// 组合接口:
//   - http.ResponseWriter: 基本的响应写入功能
//   - http.Flusher: 支持立即刷新缓冲数据到客户端（SSE、流式响应）
//   - http.Hijacker: 支持接管底层 TCP 连接（WebSocket 升级）
//
// 状态捕获方法:
//   - Status() int: 获取 HTTP 响应状态码
//   - Written() bool: 检查响应是否已开始写入
//   - Size() int64: 获取已写入的字节数
//   - Unwrap() http.ResponseWriter: 获取被包装的原始 ResponseWriter
//   - Push(target, opts) error: HTTP/2 服务器推送
//
// 重要特性:
//   - 自动捕获状态码（包括隐式的 200 OK）
//   - 记录写入的字节总数
//   - 跟踪响应是否已提交（WriteHeader 或 Write 被调用）
//   - 防止重复写入响应头
//   - 支持 WebSocket、SSE、HTTP/2 推送等高级特性
//
// 使用场景:
//   - 中间件需要记录响应状态和大小
//   - 需要在响应完成后执行日志记录
//   - 实现流式响应或服务器推送
//   - WebSocket 连接升级
//
// 示例用法:
//
//	func middleware(next http.Handler) http.Handler {
//		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//			rw := h3.NewResponse(w)
//			next.ServeHTTP(rw, r)
//			log.Printf("Status: %d, Size: %d bytes", rw.Status(), rw.Size())
//		})
//	}
type Response interface {
	http.ResponseWriter
	http.Flusher
	http.Hijacker

	// Status 返回 HTTP 响应状态码
	//
	// 返回值:
	//   - 如果调用了 WriteHeader，返回传入的状态码
	//   - 如果调用了 Write 但未调用 WriteHeader，返回 200
	//   - 如果都未调用，返回初始默认值 200
	Status() int

	// Written 检查响应是否已开始写入
	//
	// 响应在以下情况被视为已写入:
	//   - 显式调用了 WriteHeader
	//   - 调用了 Write（会隐式调用 WriteHeader）
	//
	// 响应开始写入后无法再修改状态码和响应头。
	//
	// 返回:
	//   - true: 响应已开始写入
	//   - false: 响应尚未写入，可以修改头部
	Written() bool

	// Size 返回已写入响应体的字节总数
	Size() int64

	// Unwrap 返回被包装的原始 http.ResponseWriter
	//
	// 这允许中间件访问底层的 ResponseWriter，用于类型断言或访问特定实现的功能。
	// 例如，访问 http.Flusher、http.Hijacker 等接口。
	Unwrap() http.ResponseWriter

	// Push 启动 HTTP/2 服务器推送
	//
	// 实现 http.Pusher 接口，允许服务器主动推送资源到客户端。
	// 这可以减少延迟，因为客户端不需要先请求这些资源。
	//
	// 参数:
	//   - target: 要推送的资源路径
	//   - opts: 推送选项（可选）
	//
	// 返回:
	//   - error: 如果不支持推送或推送失败，返回错误
	//
	// 注意:
	//   - 仅在 HTTP/2 中支持
	//   - HTTP/1.x 会返回错误
	//
	// 示例:
	//
	//	// 推送 CSS 和 JS 文件
	//	w.(h3.Response).Push("/static/style.css", nil)
	//	w.(h3.Response).Push("/static/app.js", nil)
	Push(target string, opts *http.PushOptions) error
}

// response 是 Response 接口的具体实现
type response struct {
	http.ResponseWriter       // 嵌入原始 ResponseWriter
	status              int   // 捕获的 HTTP 状态码
	size                int64 // 已写入的字节数
	written             bool  // 响应是否已开始写入
}

// NewResponse 创建 Response 包装器
//
// 如果传入的 ResponseWriter 已经是 Response 类型，直接返回避免重复包装。
// 默认状态码设置为 200 OK，这是 HTTP 协议的默认状态。
func NewResponse(w http.ResponseWriter) Response {
	if rw, ok := w.(*response); ok {
		return rw
	}
	if rw, ok := w.(Response); ok {
		return rw
	}
	return &response{
		ResponseWriter: w,
		status:         http.StatusOK,
	}
}

func (r *response) Status() int {
	return r.status
}

func (r *response) Size() int64 {
	return r.size
}

func (r *response) Written() bool {
	return r.written
}

func (r *response) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// WriteHeader 拦截并记录状态码
//
// 此方法会记录状态码并标记响应为已提交。
// 如果响应已经提交（WriteHeader 或 Write 已被调用），
// 再次调用此方法会被忽略并记录错误日志。
//
// 注意:
//   - HTTP 协议规定响应头只能发送一次
//   - 多次调用 WriteHeader 是编程错误，应该避免
//   - 标准库的行为是忽略后续调用（但可能记录警告）
func (r *response) WriteHeader(code int) {
	if r.written {
		// 响应已提交，无法修改状态码，只能记录错误
		log.Printf("attempt to write header after response committed")
		return
	}

	r.status = code
	r.written = true
	r.ResponseWriter.WriteHeader(code)
}

// Write 实现 io.Writer 接口，写入响应体数据
//
// 如果在调用 Write 之前没有调用 WriteHeader，
// 会自动调用 WriteHeader(200) 发送响应头。
//
// 此方法会:
//   - 自动提交响应（如果尚未提交）
//   - 记录写入的字节数
//   - 将数据写入底层的 ResponseWriter
//
// 返回:
//   - n: 成功写入的字节数
//   - err: 写入过程中的错误（如果有）
func (r *response) Write(p []byte) (size int, err error) {
	if !r.written {
		// 默认状态码为 200 OK（如果处理器不显式调用 WriteHeader）
		if r.status == 0 {
			r.status = http.StatusOK
		}
		r.WriteHeader(r.status)
	}

	// if r.method != "HEAD" {
	size, err = r.ResponseWriter.Write(p)
	r.size += int64(size)
	// }

	return
}

func (rw *response) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := rw.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("the ResponseWriter doesn't support the Hijacker interface")
	}
	return hijacker.Hijack()
}

func (rw *response) Flush() {
	flusher, ok := rw.ResponseWriter.(http.Flusher)
	if ok {
		flusher.Flush()
	}
}

func (rw *response) Push(target string, opts *http.PushOptions) error {
	pusher, ok := rw.ResponseWriter.(http.Pusher)
	if !ok {
		return errors.New("the ResponseWriter doesn't support the Pusher interface")
	}
	return pusher.Push(target, opts)
}
