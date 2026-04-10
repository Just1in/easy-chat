/*
自己实现的websocket不自带jwt功能，因此要自己实现
前边user功能能直接用jwt是因为go-zero的rest包自带jwt鉴权，自动把jwt数据放入context中
*/

package handler

import (
	"context"
	"easy-chat/apps/im/ws/internal/svc"
	"easy-chat/pkg/ctxdata"
	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/token"
	"net/http"
)

type JwtAuth struct {
	svc    *svc.ServiceContext
	parser *token.TokenParser
	logx.Logger
}

func NewJwtAuth(svc *svc.ServiceContext) *JwtAuth {
	return &JwtAuth{
		svc:    svc,
		parser: token.NewTokenParser(),
		Logger: logx.WithContext(context.Background()),
	}
}

// 鉴权，其实就是把jwt中的数据拿出来验证，然后再保存到WithValue中
func (j *JwtAuth) Auth(w http.ResponseWriter, r *http.Request) bool {
	// 处理websocket子协议的验证
	if token := r.Header.Get("sec-websocket-protocol"); token != "" {
		r.Header.Set("Authorization", token)
	}

	token, err := j.parser.ParseToken(r, j.svc.Config.JwtAuth.AccessSecret, "")
	if err != nil {
		j.Errorf("parse token err: %v", err)
		return false
	}

	if !token.Valid {
		return false
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false
	}

	*r = *r.WithContext(context.WithValue(context.Background(), ctxdata.Identify, claims[ctxdata.Identify]))

	return true
}

func (j *JwtAuth) UserId(r *http.Request) string {
	return ctxdata.GetUId(r.Context())
}
