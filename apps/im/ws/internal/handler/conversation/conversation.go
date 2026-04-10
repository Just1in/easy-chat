/*
消息收发模型的前半段，解析客户端发送的消息，然后推送给kafka
这部分只区分单聊和群聊的会话id
*/

package conversation

import (
	"easy-chat/apps/im/ws/internal/svc"
	"easy-chat/apps/im/ws/websocket"
	"easy-chat/apps/im/ws/ws"
	"easy-chat/apps/task/mq/mq"
	"easy-chat/pkg/constants"
	"easy-chat/pkg/wuid"
	"fmt"
	"github.com/mitchellh/mapstructure"
	"time"
)

func Chat(svc *svc.ServiceContext) websocket.HandlerFunc {
	return func(srv *websocket.Server, conn *websocket.Conn, msg *websocket.Message) {
		var data ws.Chat
		// map转化为结构体
		err := mapstructure.Decode(msg.Data, &data)
		if err != nil {
			srv.Send(websocket.NewErrMessage(err), conn)
			return
		}

		// 没说ConversationId则自己赋值
		if data.ConversationId == "" {
			switch data.ChatType {
			case constants.SingleChatType:
				data.ConversationId = wuid.CombineId(conn.Uid, data.RecvId)
			case constants.GroupChatType:
				data.ConversationId = data.RecvId
			}
		}

		// ----------------- 使用kafka的方法 ----------------------
		pushData := mq.MsgChatTransfer{
			ConversationId: data.ConversationId,
			ChatType:       data.ChatType,
			SendId:         conn.Uid,
			RecvId:         data.RecvId,
			SendTime:       time.Now().UnixMilli(),
			MType:          data.MType,
			Content:        data.Content,
			MsgId:          data.MsgId,
		}

		// 🚀 将原本的同步 Push 改为 Goroutine 异步投递
		go func(msg mq.MsgChatTransfer) {
			t1 := time.Now().UnixMilli()
			if pushErr := svc.MsgChatTransferClient.Push(&msg); pushErr != nil {
				srv.Send(websocket.NewErrMessage(err), conn)
			}
			fmt.Printf("🔴 [性能打点] 1. WS投递到Kafka耗时: %d ms\n", time.Now().UnixMilli()-t1)
		}(pushData) // 传值进去，避免并发指针争用

		// ----------------- 以下是不使用kafka的普通方法 ----------------------

		//// 消息记录保存到数据库中
		//err = logic.NewConversation(context.Background(), srv, svc).SingleChat(&data, conn.Uid)
		//if err != nil {
		//	srv.Send(websocket.NewErrMessage(err), conn)
		//	return
		//}
		//
		//srv.SendByUserId(websocket.NewMessage(conn.Uid, ws.Chat{
		//	ConversationId: data.ConversationId,
		//	SendId:         conn.Uid,
		//	RecvId:         data.RecvId,
		//	ChatType:       data.ChatType,
		//	Msg:            data.Msg,
		//	SendTime:       time.Now().UnixMilli(),
		//}), data.RecvId)
	}
}

func MarkRead(svc *svc.ServiceContext) websocket.HandlerFunc {
	return func(srv *websocket.Server, conn *websocket.Conn, msg *websocket.Message) {
		var data ws.MarkRead
		// map转化为结构体
		err := mapstructure.Decode(msg.Data, &data)
		if err != nil {
			srv.Send(websocket.NewErrMessage(err), conn)
			return
		}
		err = svc.MsgReadTransferClient.Push(&mq.MsgMarkRead{
			ChatType:       data.ChatType,
			SendId:         conn.Uid,
			RecvId:         data.RecvId,
			ConversationId: data.ConversationId,
			MsgIds:         data.MsgIds,
		})
		if err != nil {
			srv.Send(websocket.NewErrMessage(err), conn)
		}
	}
}
