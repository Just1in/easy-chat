/*
消息收发模型的后半段，推送服务器处理后的消息给客户端
这部分群聊就是循环单聊，对每个群成员单聊
*/

package push

import (
	"easy-chat/apps/im/ws/internal/svc"
	"easy-chat/apps/im/ws/websocket"
	"easy-chat/apps/im/ws/ws"
	"easy-chat/pkg/constants"
	"fmt"
	"github.com/mitchellh/mapstructure"
	"time"
)

// 推送消息给用户
func Push(svc *svc.ServiceContext) websocket.HandlerFunc {
	return func(srv *websocket.Server, conn *websocket.Conn, msg *websocket.Message) {
		var data ws.Push
		if err := mapstructure.Decode(msg.Data, &data); err != nil {
			srv.Send(websocket.NewErrMessage(err))
			return
		}
		fmt.Printf("🔵 [性能打点] 4. WS收到MQ请求准备发给User B, 距最初发送已流失: %d ms\n", time.Now().UnixMilli()-data.SendTime)

		switch data.ChatType {
		case constants.SingleChatType:
			single(srv, &data, data.RecvId)
		case constants.GroupChatType:
			group(srv, &data)
		}
	}
}

func single(srv *websocket.Server, data *ws.Push, recvId string) error {
	rConn := srv.GetConn(recvId)
	if rConn == nil {
		return nil
	}

	srv.Infof("push msg %v\n", data)
	return srv.Send(websocket.NewMessage(data.SendId, &ws.Chat{
		ConversationId: data.ConversationId,
		SendId:         data.SendId,
		RecvId:         data.RecvId,
		ChatType:       data.ChatType,
		Msg: ws.Msg{
			MsgId:       data.MsgId,
			MType:       data.MType,
			ReadRecords: data.ReadRecords,
			Content:     data.Content,
		},
		SendTime: data.SendTime,
	}), rConn)
}

// 群聊就是多个私聊，使用并发发送
func group(srv *websocket.Server, data *ws.Push) error {
	// =============== 闭包陷阱 ===============
	// 根本原因是闭包捕获变量的值本质是捕获变量的地址，并且srv.Schedule任务并不是实时执行
	// range的id一直是同一个变量，只是在修改值，但是内存地址没变，直接使
	// 用srv.Schedule那single中的id用的就是那个地址的值，也就是最后一个id值，
	// 为了避免这个闭包陷阱，需要一直用新变量传参，因此有以下两种方式，一是用函数
	// 因为函数参数每次都是新地址，二是直接用新变量，这显然也是新地址
	for _, id := range data.RecvIds {
		func(id string) {
			srv.Schedule(func() {
				single(srv, data, id)
			})
		}(id)
	}

	// 另一种方法
	//for _, id := range data.RecvIds {
	//	userId := id
	//	srv.Schedule(func() {
	//		single(srv, data, userId)
	//	})
	//}
	return nil
}
