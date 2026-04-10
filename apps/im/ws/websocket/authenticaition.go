package websocket

import (
	"fmt"
	"net/http"
	"time"
)

type Authenticaition interface {
	Auth(w http.ResponseWriter, r *http.Request) bool
	UserId(r *http.Request) string
}

type authenticaition struct {
}

func (authenticaition) Auth(w http.ResponseWriter, r *http.Request) bool {
	return true
}

func (authenticaition) UserId(r *http.Request) string {
	query := r.URL.Query()
	if query != nil && query.Has("userId") {
		return query.Get("userId")
	}
	// 没找到就返回时间戳
	return fmt.Sprintf("%v", time.Now().UnixMilli())
}
