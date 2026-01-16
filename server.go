package h3

import (
	"context"
	"log"
	"net"
	"net/http"
)

// Server HTTP 服务器
type Server struct {
	addr  string          // 监听地址
	mux   Mux             // 路由复用器
	servs []Servlet       // Servlet 服务列表（实现了 Servlet 接口的组件）
	exit  chan chan error // 优雅关闭通道
}

// NewServer 创建 HTTP 服务器实例
func NewServer(addr string, mux Mux) *Server {
	return &Server{
		addr: addr,
		mux:  mux,
		exit: make(chan chan error),
	}
}

// Use 添加全局中间件
func (s *Server) Use(middleware func(http.Handler) http.Handler) {
	s.mux.Use(middleware)
}

// Register 注册组件到服务器
//
// 此方法会将组件的路由挂载到服务器的主路由器上。
// 如果组件实现了 Servlet 接口，还会将其添加到服务列表中，
// 以便在服务器启动和关闭时自动调用其 Start 和 Stop 方法。
//
// 参数:
//   - c: 要注册的组件
func (s *Server) Register(c Component) {
	// 挂载组件路由
	s.mux.Mount(c.Prefix(), c.Mux())

	// 如果组件实现了 Servlet 接口，添加到服务列表
	if serv, ok := c.(Servlet); ok {
		s.servs = append(s.servs, serv)
	}
}

// Start 启动 HTTP 服务器(非阻塞)
//
// 此方法会按顺序执行以下操作:
//  1. 验证监听地址格式
//  2. 启动所有注册的 Servlet 组件（调用 Start 方法）
//  3. 启动 HTTP 服务器（在后台 goroutine 中）
//  4. 设置优雅关闭处理（在后台 goroutine 中等待 Stop 信号）
//
// 如果任何 Servlet 的 Start 方法返回错误，整个启动过程会失败。
//
// 参数:
//   - ctx: 用于 Servlet 启动的上下文
//
// 返回:
//   - error: 地址无效或 Servlet 启动失败时返回错误
func (s *Server) Start(ctx context.Context) error {
	// 验证监听地址格式
	if _, _, err := net.SplitHostPort(s.addr); err != nil {
		return err
	}

	// 启动所有 Servlet 组件
	for i, serv := range s.servs {
		if err := serv.Start(ctx); err != nil {
			// 如果启动失败，逆序停止已启动的 Servlet 组件
			for j := i - 1; j >= 0; j-- {
				if err := s.servs[j].Stop(); err != nil {
					log.Println(err)
				}
				i--
			}
			return err
		}
	}

	lctx, cancel := context.WithCancel(context.Background())

	server := &http.Server{
		Addr:    s.addr,
		Handler: s.mux,
		BaseContext: func(net.Listener) context.Context {
			return lctx
		},
	}

	// 优雅关闭处理
	go func() {
		defer cancel()
		exit := <-s.exit

		// 逆序停止所有 Servlet 组件
		for i := len(s.servs) - 1; i >= 0; i-- {
			if err := s.servs[i].Stop(); err != nil {
				log.Println(err)
			}
		}

		// 关闭 HTTP 服务器并返回结果
		exit <- server.Shutdown(lctx)
	}()

	go func() {
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Panicln(err)
		}
	}()

	return nil
}

// Stop 优雅停止 HTTP 服务器
func (s *Server) Stop(ctx context.Context) error {
	exit := make(chan error)
	s.exit <- exit
	return <-exit
}
