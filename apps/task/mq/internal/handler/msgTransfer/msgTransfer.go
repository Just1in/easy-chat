/*
基类，其他两个类都会用这个类
*/

package msgTransfer

import (
	"context"
	"easy-chat/apps/im/ws/websocket"
	"easy-chat/apps/im/ws/ws"
	"easy-chat/apps/social/rpc/social"
	"easy-chat/apps/task/mq/internal/svc"
	"easy-chat/pkg/constants"
	"github.com/zeromicro/go-zero/core/logx"
)

type baseMsgTransfer struct {
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewBaseMsgTransfer(svcCtx *svc.ServiceContext) *baseMsgTransfer {
	return &baseMsgTransfer{
		svcCtx: svcCtx,
		Logger: logx.WithContext(context.Background()),
	}
}

func (m *baseMsgTransfer) Transfer(ctx context.Context, data *ws.Push) error {
	var err error
	switch data.ChatType {
	case constants.SingleChatType:
		err = m.single(data)
	case constants.GroupChatType:
		err = m.group(ctx, data)
	}
	return err
}

func (m *baseMsgTransfer) single(data *ws.Push) error {
	// 推送消息，消息格式必须使用统一的websocket.Message
	return m.svcCtx.WsClient.Send(websocket.Message{
		FrameType: websocket.FrameData,
		Method:    "push",
		FromId:    constants.SYSTEM_ROOT_UID,
		Data:      data,
	})
}

func (m *baseMsgTransfer) group(ctx context.Context, data *ws.Push) error {
	// 获取群中所有用户，使用social服务获取
	users, err := m.svcCtx.SocialClient.GroupUsers(ctx, &social.GroupUsersReq{GroupId: data.RecvId})
	if err != nil {
		return err
	}
	data.RecvIds = make([]string, 0, len(users.List))
	for _, user := range users.List {
		// 不能给自己再发一遍
		if user.UserId == data.SendId {
			continue
		}
		data.RecvIds = append(data.RecvIds, user.UserId)
	}
	return m.svcCtx.WsClient.Send(websocket.Message{
		FrameType: websocket.FrameData,
		Method:    "push",
		FromId:    constants.SYSTEM_ROOT_UID,
		Data:      data,
	})
}
