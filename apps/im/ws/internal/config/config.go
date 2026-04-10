package config

import (
	"github.com/zeromicro/go-zero/core/service"
)

type Config struct {

	// 配置go-zero的日志处理、性能监控、系统指标监听等功能
	service.ServiceConf

	ListenOn string

	JwtAuth struct {
		AccessSecret string
	}

	Mongo struct {
		Url string
		Db  string
	}

	MsgChatTransfer struct {
		Topic string
		Addrs []string
	}

	MsgReadTransfer struct {
		Topic string
		Addrs []string
	}
}
