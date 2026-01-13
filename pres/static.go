package pres

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Static 提供静态文件服务的中间件
// prefix: URL 路径前缀，如 "/uploads"
// dir: 文件系统目录路径，如 "./uploads"
func Static(prefix, dir string) func(http.Handler) http.Handler {
	// 确保目录存在
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Printf("failed to create static files directory: dir=%s error=%v", dir, err)
	}

	// 创建文件服务器
	fileServer := http.StripPrefix(prefix, http.FileServer(http.Dir(dir)))

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 只处理以 prefix 开头的请求
			if strings.HasPrefix(r.URL.Path, prefix) {
				// 安全检查：防止路径遍历攻击
				cleanPath := filepath.Clean(r.URL.Path)
				if !strings.HasPrefix(cleanPath, prefix) {
					http.Error(w, "Forbidden", http.StatusForbidden)
					return
				}

				// 提供静态文件服务
				fileServer.ServeHTTP(w, r)
				return
			}

			// 不是静态文件请求，交给下一个处理器
			next.ServeHTTP(w, r)
		})
	}
}
