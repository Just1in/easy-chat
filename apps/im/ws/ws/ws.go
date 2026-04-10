/*
定义了聊天的数据结构，就是具体聊天使用的数据结构
*/

package ws

import "easy-chat/pkg/constants"

type (
	//Go在默认情况下会将interface{}类型字段中的JSON对象解析为map[string]interface{}类型
	//为了实现map[string]interface{}到结构体的快速转换用到了mapstructure包
	Msg struct {
		MsgId           string `mapstructure:"msgId"`
		constants.MType `mapstructure:"mType"`
		Content         string            `mapstructure:"content"`
		ReadRecords     map[string]string `mapstructure:"readRecords"`
	}

	//这是Message消息体中的Data字段
	Chat struct {
		ConversationId     string `mapstructure:"conversationId"`
		SendId             string `mapstructure:"sendId"`
		RecvId             string `mapstructure:"recvId"`
		constants.ChatType `mapstructure:"chatType"`
		Msg                `mapstructure:"msg"`
		SendTime           int64 `mapstructure:"sendTime"`
	}

	// 接收kafka消费后的消息，和mq.MsgChatTransfer一样
	Push struct {
		MsgId              string `mapstructure:"msgId"`
		ConversationId     string `mapstructure:"conversationId"`
		constants.ChatType `mapstructure:"chatType"`
		SendId             string   `mapstructure:"sendId"`
		RecvId             string   `mapstructure:"recvId"`
		SendTime           int64    `mapstructure:"sendTime"`
		RecvIds            []string `mapstructure:"recvIds"`
		// key是聊天记录id，value是编码后的已读列表，其实保存的就是聊天记录和已读列表
		ReadRecords     map[string]string     `mapstructure:"readRecords"`
		ContentType     constants.ContentType `mapstructure:"contentType"`
		constants.MType `mapstructure:"mType"`
		Content         string `mapstructure:"content"`
	}

	// 接收客户端发来的已读信息
	MarkRead struct {
		constants.ChatType `mapstructure:"chatType"`
		// 群聊的RecvId就是群Id
		RecvId         string   `mapstructure:"recvId"`
		ConversationId string   `mapstructure:"conversationId"`
		MsgIds         []string `mapstructure:"msgIds"`
	}
)
