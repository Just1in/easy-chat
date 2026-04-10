package svc

import (
	"easy-chat/apps/im/immodels"
	"easy-chat/apps/im/ws/internal/config"
	"easy-chat/apps/task/mq/mqclient"
)

type ServiceContext struct {
	Config                         config.Config
	mqclient.MsgChatTransferClient // 用于给kafka发送消息
	mqclient.MsgReadTransferClient
	immodels.ChatLogModel
}

func NewServiceContext(config config.Config) *ServiceContext {
	return &ServiceContext{
		Config:                config,
		ChatLogModel:          immodels.MustChatLogModel(config.Mongo.Url, config.Mongo.Db),
		MsgChatTransferClient: mqclient.NewMsgChatTransferClient(config.MsgChatTransfer.Addrs, config.MsgChatTransfer.Topic),
		MsgReadTransferClient: mqclient.NewMsgReadTransferClient(config.MsgReadTransfer.Addrs, config.MsgReadTransfer.Topic),
	}
}
