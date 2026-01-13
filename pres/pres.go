package pres

import "net/http"

// contextKey 用于在 context 中存储值的键类型
// 使用结构体而非字符串可以避免键冲突
type contextKey struct {
	name string
}

// String 返回 contextKey 的字符串表示
func (c contextKey) String() string {
	return "contextKey{name:" + c.name + "}"
}

func DefaultSkipper(*http.Request) bool {
	return false
}
