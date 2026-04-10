/**
定义kafka可以接收和处理的消息格式
*/

package mq

import "easy-chat/pkg/constants"

// kafka使用的聊天信息格式，和ws.Chat基本一模一样
type MsgChatTransfer struct {
	MsgId              string `json:"msgId"`
	ConversationId     string `json:"conversationId"`
	constants.ChatType `json:"chatType"`
	SendId             string   `json:"sendId"`
	RecvId             string   `json:"recvId"`
	RecvIds            []string `json:"recvIds"`
	SendTime           int64    `json:"sendTime"`

	constants.MType `json:"mType"`
	Content         string `json:"content"`
}

type MsgMarkRead struct {
	constants.ChatType `json:"chatType"`
	SendId             string   `json:"sendId"`
	RecvId             string   `json:"recvId"`
	ConversationId     string   `json:"conversationId"`
	MsgIds             []string `json:"msgIds"`
}
