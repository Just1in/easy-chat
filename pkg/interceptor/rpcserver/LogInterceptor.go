package rpcserver

import (
	"context"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
	zerr "github.com/zeromicro/x/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func LogInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	// handler就是路由处理，这个函数相当于执行后续操作了，然后获取返回结果
	resp, err = handler(ctx, req)

	if err == nil {
		return resp, nil
	}

	// 记录日志
	logx.WithContext(ctx).Errorf("【RPC SERVER ERR】 %v", err)

	//解析出errors.Wrap中的原始错误，这个错误是基于xerr的，xerr实现的是go-zero的错误接口
	causeErr := errors.Cause(err)
	if e, ok := causeErr.(*zerr.CodeMsg); ok {
		// 转换成 gRPC 客户端可以理解的 `status.Error`
		err = status.Error(codes.Code(e.Code), e.Msg)
	}
	return resp, err
}
