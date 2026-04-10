package config

import (
	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	service.ServiceConf
	ListenOn string

	MsgChatTransfer kq.KqConf
	MsgReadTransfer kq.KqConf

	Redisx redis.RedisConf
	Mongo  struct {
		Url string
		Db  string
	}

	// rpc配置使用这个加载
	SocialRpc zrpc.RpcClientConf

	Ws struct {
		Host string
	}

	MsgReadHandler struct {
		GroupMsgHandler              int
		GroupMsgReadRecordDelayTime  int64
		GroupMsgReadRecordDelayCount int
	}
}
