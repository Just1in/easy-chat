package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	// yaml中的ListenOn和Etcd都是该配置文件需要的信息
	zrpc.RpcServerConf

	Mongo struct {
		Url string
		Db  string
	}
}
