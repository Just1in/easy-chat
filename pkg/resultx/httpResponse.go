package resultx

import (
	"context"
	"easy-chat/pkg/xerr"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
	zrpcErr "github.com/zeromicro/x/errors"
	"google.golang.org/grpc/status"
	"net/http"
)

type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

func Success(data interface{}) *Response {
	return &Response{
		Code: 200, //这个200并不是http的状态码200，而是业务状态码，只不过恰好是200
		Msg:  "",
		Data: data,
	}
}

func Fail(code int, msg string) *Response {
	return &Response{
		Code: code,
		Msg:  msg,
		Data: nil,
	}
}

// 成功时的http状态码一般都是200，因此并不需要显式设置，只需要返回响应体
func OkHandler(_ context.Context, v interface{}) any {
	return Success(v)
}

// 失败时http的状态码可以有多种，因此需要显式设置
func ErrHandler(name string) func(ctx context.Context, err error) (int, any) {
	return func(ctx context.Context, err error) (int, any) {
		errCode := xerr.SERVER_COMMON_ERROR
		errMsg := xerr.ErrMsg(errCode)

		// 解析用errors.Wrap的原始错误
		causeErr := errors.Cause(err)
		// 判断是否是本地的错误
		if e, ok := causeErr.(*zrpcErr.CodeMsg); ok {
			errCode = e.Code
			errMsg = e.Msg
		} else { // rpc服务返回的错误，rpc服务中所有类型的错误在传输时都会包装为grpc错误，因此都会进入这个判断分支
			if gstatus, ok := status.FromError(causeErr); ok {
				errCode = int(gstatus.Code())
				errMsg = gstatus.Message()
			}
		}
		logx.WithContext(ctx).Errorf("【%s】 err %v", name, err)

		// 错误就得按照这个格式输出
		return http.StatusBadRequest, Fail(errCode, errMsg)
	}
}
