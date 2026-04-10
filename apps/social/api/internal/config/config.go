package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf

	// 配置rpc服务端的配置，用于生成客户端
	SocialRpc zrpc.RpcClientConf

	UserRpc zrpc.RpcClientConf

	ImRpc zrpc.RpcClientConf

	Redisx redis.RedisConf

	JwtAuth struct {
		AccessSecret string
		//AccessExpire int64
	}
}
