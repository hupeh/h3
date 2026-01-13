# H3

H3 是一个轻量级、高性能的 Go HTTP 框架，基于 Go 1.22+ 的增强路由功能构建。

## 特性

- 🚀 **基于标准库** - 使用 Go 1.22+ 的 `http.ServeMux` 增强路由
- 🧩 **组件化架构** - 通过 Component 模式实现模块化应用结构
- 🔌 **中间件支持** - 洋葱模型中间件链，支持全局和路由级中间件
- 📊 **响应包装** - 自动捕获 HTTP 状态码、响应大小和写入状态
- 🛡️ **内置中间件** - 提供常用中间件：日志、恢复、超时、请求 ID 等
- ⚡ **优雅关闭** - 内置优雅关闭支持
- 🎯 **类型安全** - 完全的类型安全，无反射

## 安装

```bash
go get github.com/hupeh/h3
```

**要求**: Go 1.22 或更高版本

## 快速开始

```go
package main

import (
    "net/http"
    "github.com/hupeh/h3"
    "github.com/hupeh/h3/pres"
)

func main() {
    // 创建路由器
    mux := h3.NewMux()
    
    // 添加中间件
    mux.Use(pres.RequestLogger(pres.RequestLoggerConfig{}))
    mux.Use(pres.Recover(pres.RecoverConfig{}))
    
    // 注册路由
    mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Hello, H3!"))
    })
    
    mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
        id := r.PathValue("id")
        w.Write([]byte("User ID: " + id))
    })
    
    // 启动服务器
    server := h3.NewServer(":8080", mux)
    server.Start()
}
```

## 核心概念

### 1. Mux (路由复用器)

Mux 是 H3 的核心路由器，包装了 Go 1.22+ 的 `http.ServeMux`：

```go
mux := h3.NewMux()

// 注册处理器
mux.Handle("GET /api/users", usersHandler)
mux.HandleFunc("POST /api/users", createUser)

// 挂载子路由
apiMux := h3.NewMux()
apiMux.HandleFunc("GET /status", getStatus)
mux.Mount("/api", apiMux)
```

### 2. Component (组件)

Component 是可独立注册的路由模块，用于组织大型应用：

```go
// 创建用户模块
usersComponent := h3.NewComponent("/users")
usersComponent.Mux().HandleFunc("GET /", listUsers)
usersComponent.Mux().HandleFunc("GET /{id}", getUser)
usersComponent.Mux().HandleFunc("POST /", createUser)

// 创建管理员模块
adminComponent := h3.NewComponent("/admin")
adminComponent.Mux().HandleFunc("GET /dashboard", dashboard)

// 注册到服务器
server := h3.NewServer(":8080", h3.NewMux())
server.Register(usersComponent)
server.Register(adminComponent)
server.Start()
```

### 3. Response (响应包装器)

Response 自动包装 `http.ResponseWriter`，捕获响应信息：

```go
mux.Use(func(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        rw := h3.NewResponse(w)
        next.ServeHTTP(rw, r)
        
        // 记录响应信息
        log.Printf("Status: %d, Size: %d bytes, Written: %v",
            rw.Status(), rw.Size(), rw.Written())
    })
})
```

Response 接口支持高级特性：

```go
// HTTP/2 服务器推送
rw.Push("/static/style.css", nil)

// 流式响应 (SSE)
fmt.Fprintf(rw, "data: %s\n\n", message)
rw.Flush()

// WebSocket 升级
conn, buf, err := rw.Hijack()
```

### 4. Middleware (中间件)

中间件采用标准的 `func(http.Handler) http.Handler` 签名：

```go
// 自定义中间件
func Logger(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(w, r)
        log.Printf("%s %s - %v", r.Method, r.URL.Path, time.Since(start))
    })
}

// 使用中间件
mux.Use(Logger)
```

中间件执行顺序遵循洋葱模型：

```
Request → M1 → M2 → M3 → Handler → M3 → M2 → M1 → Response
```

## 内置中间件

### RequestLogger - 请求日志

记录每个 HTTP 请求的详细信息：

```go
mux.Use(pres.RequestLogger(pres.RequestLoggerConfig{
    Skiper: func(r *http.Request) bool {
        return r.Method == "OPTIONS" // 跳过 OPTIONS 请求
    },
}))

// 输出: 2026/01/13 10:30:45 200 GET /api/users 15.234ms 1024
```

### Recover - Panic 恢复

捕获 panic 并返回 500 错误，防止服务崩溃：

```go
mux.Use(pres.Recover(pres.RecoverConfig{
    ErrorHandler: func(w http.ResponseWriter, r *http.Request, err any) {
        log.Printf("Panic recovered: %v", err)
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
    },
}))
```

### RequestID - 请求追踪

为每个请求生成唯一 ID，格式：`hostname/random-NNNNNN`

```go
mux.Use(pres.RequestID())

// 在处理器中获取
func handler(w http.ResponseWriter, r *http.Request) {
    requestID := pres.GetRequestID(r.Context())
    log.Printf("Request ID: %s", requestID)
}
```

### Timeout - 请求超时

为请求设置超时限制：

```go
// 30 秒超时
mux.Use(pres.Timeout(30 * time.Second))

func handler(w http.ResponseWriter, r *http.Request) {
    // 必须检查 context 是否已取消
    select {
    case <-r.Context().Done():
        return
    default:
        // 执行耗时操作
    }
}
```

### Heartbeat - 健康检查

提供健康检查端点，适用于 Kubernetes 等容器编排系统：

```go
// 监听多个路径
mux.Use(pres.Heartbeat("/health", "/healthz", "/ping"))

// GET /health -> 200 OK
// GET /healthz -> 200 OK
// HEAD /ping -> 200 OK
```

### Sunset - API 弃用通知

实现 RFC 8594，通知客户端 API 即将废弃：

```go
sunsetTime := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
mux.Use(pres.Sunset(
    sunsetTime,
    `</api/v2>; rel="successor-version"`,
    `</docs/migration>; rel="help"`,
))

// Response headers:
// Sunset: Tue, 31 Dec 2026 00:00:00 GMT
// Deprecation: Tue, 31 Dec 2026 00:00:00 GMT
// Link: </api/v2>; rel="successor-version"
// Link: </docs/migration>; rel="help"
```

### Static - 静态文件服务

提供静态文件服务，支持路径遍历保护：

```go
mux.Use(pres.Static("/static", "./public"))

// GET /static/style.css -> ./public/style.css
// GET /static/js/app.js -> ./public/js/app.js
```

## 完整示例

### 模块化应用

```go
package main

import (
    "encoding/json"
    "net/http"
    "time"
    "github.com/hupeh/h3"
    "github.com/hupeh/h3/pres"
)

// User 模块
func NewUsersComponent() h3.Component {
    c := h3.NewComponent("/users")
    mux := c.Mux()
    
    // 用户列表
    mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
        users := []map[string]string{
            {"id": "1", "name": "Alice"},
            {"id": "2", "name": "Bob"},
        }
        json.NewEncoder(w).Encode(users)
    })
    
    // 用户详情
    mux.HandleFunc("GET /{id}", func(w http.ResponseWriter, r *http.Request) {
        id := r.PathValue("id")
        user := map[string]string{"id": id, "name": "User " + id}
        json.NewEncoder(w).Encode(user)
    })
    
    return c
}

// Admin 模块
func NewAdminComponent() h3.Component {
    c := h3.NewComponent("/admin")
    mux := c.Mux()
    
    // 管理员专用中间件
    mux.Use(func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // 权限检查
            token := r.Header.Get("Authorization")
            if token == "" {
                http.Error(w, "Unauthorized", http.StatusUnauthorized)
                return
            }
            next.ServeHTTP(w, r)
        })
    })
    
    mux.HandleFunc("GET /dashboard", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Admin Dashboard"))
    })
    
    return c
}

func main() {
    // 创建根路由器
    mux := h3.NewMux()
    
    // 全局中间件
    mux.Use(pres.RequestLogger(pres.RequestLoggerConfig{}))
    mux.Use(pres.Recover(pres.RecoverConfig{}))
    mux.Use(pres.RequestID())
    mux.Use(pres.Timeout(30 * time.Second))
    mux.Use(pres.Heartbeat("/health"))
    
    // 根路由
    mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Welcome to H3!"))
    })
    
    // 创建服务器并注册组件
    server := h3.NewServer(":8080", mux)
    server.Register(NewUsersComponent())
    server.Register(NewAdminComponent())
    
    // 启动服务器
    server.Start()
}
```

### 优雅关闭

```go
func main() {
    mux := h3.NewMux()
    mux.HandleFunc("GET /", handler)
    
    server := h3.NewServer(":8080", mux)
    
    // 在 goroutine 中启动
    go server.Start()
    
    // 等待信号
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
    <-sigChan
    
    // 优雅关闭
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    
    if err := server.Stop(ctx); err != nil {
        log.Printf("Server shutdown error: %v", err)
    }
}
```

## 路由模式

H3 使用 Go 1.22+ 的路由模式语法：

```go
mux.HandleFunc("GET /users", listUsers)              // 精确匹配
mux.HandleFunc("GET /users/{id}", getUser)           // 路径参数
mux.HandleFunc("GET /files/{path...}", serveFile)    // 通配符
mux.HandleFunc("POST /users", createUser)            // 方法匹配
mux.HandleFunc("/about", about)                      // 所有方法
```

访问路径参数：

```go
func handler(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")
    path := r.PathValue("path")
}
```

## 性能

H3 直接基于标准库的 `http.ServeMux`，性能接近原生 Go HTTP 服务器：

- 零反射
- 最小内存分配
- 高效的路由匹配
- 轻量级中间件链

## 测试

```bash
# 运行所有测试
go test ./...

# 运行测试并显示覆盖率
go test -cover ./...

# 详细测试输出
go test -v ./...
```

当前测试覆盖率：**95.4%**

## 与其他框架对比

| 特性 | H3 | Chi | Echo | Gin |
|-----|-----|-----|------|-----|
| 基于标准库 | ✅ | ✅ | ❌ | ❌ |
| Go 1.22+ 路由 | ✅ | ❌ | ❌ | ❌ |
| 零反射 | ✅ | ✅ | ❌ | ❌ |
| 组件化 | ✅ | ❌ | ❌ | ❌ |
| 优雅关闭 | ✅ | ✅ | ✅ | ✅ |
| 中间件 | ✅ | ✅ | ✅ | ✅ |

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！

## 相关项目

- [github.com/hupeh/cli](https://github.com/hupeh/cli) - CLI 命令行框架
- [github.com/hupeh/gohtml](https://github.com/hupeh/gohtml) - Go HTML 模板渲染
- [github.com/hupeh/morph](https://github.com/hupeh/morph) - 数据库迁移工具
