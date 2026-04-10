package msgTransfer

import (
	"context"
	"easy-chat/apps/im/immodels"
	"easy-chat/apps/im/ws/ws"
	"easy-chat/apps/task/mq/internal/svc"
	"easy-chat/apps/task/mq/mq"
	"easy-chat/pkg/bitmap"
	"encoding/json"
	"fmt"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type MsgChatTransfer struct {
	*baseMsgTransfer
}

func NewMsgChatTransfer(svc *svc.ServiceContext) *MsgChatTransfer {
	return &MsgChatTransfer{
		NewBaseMsgTransfer(svc),
	}
}

// kafka消费websocket发送过来的消息，做两个操作：1.保存对话到数据库 2.推送消息给websocket
func (m *MsgChatTransfer) Consume(ctx context.Context, key, value string) error {
	var data mq.MsgChatTransfer

	err := json.Unmarshal([]byte(value), &data)
	if err != nil {
		return err
	}

	// 打点 2：测试 Kafka 消费延迟
	t2 := time.Now().UnixMilli()
	fmt.Printf("🟡 [性能打点] 2. MQ从Kafka拉到消息, 距最初发送已流失: %d ms\n", t2-data.SendTime)

	msgId := primitive.NewObjectID()
	
	// 打点 3：测试 MQ 推送给内部 WS 的延迟
	t3 := time.Now().UnixMilli()
	// 🚀 优化 1：立刻调用 Transfer 推送给目标用户，不让 User B 等待
	err = m.Transfer(ctx, &ws.Push{
		MsgId:          msgId.Hex(), // 使用生成的 ID
		ConversationId: data.ConversationId,
		ChatType:       data.ChatType,
		SendId:         data.SendId,
		RecvId:         data.RecvId,
		SendTime:       data.SendTime,
		RecvIds:        data.RecvIds,
		MType:          data.MType,
		Content:        data.Content,
	})

	fmt.Printf("🟢 [性能打点] 3. MQ内部WS(m.Transfer)执行耗时: %d ms\n", time.Now().UnixMilli()-t3)

	// 🚀 优化 2：开启独立的 Goroutine 异步将聊天记录写入 MongoDB
	// 注意：必须使用 context.Background()，因为主 ctx 会在 Consume 结束时被取消
	go func(pushData mq.MsgChatTransfer, id primitive.ObjectID) {
		bgCtx := context.Background()
		if dbErr := m.addChatLog(bgCtx, id, &pushData); dbErr != nil {
			fmt.Printf("【严重】异步写入 MongoDB 失败: %v\n", dbErr)
			// 在完善的系统中，这里可以加入死信队列(DLQ)重试机制
		}
	}(data, msgId)

	return err
}

// 保存聊天记录到mongodb
func (m *MsgChatTransfer) addChatLog(ctx context.Context, msgId primitive.ObjectID, data *mq.MsgChatTransfer) error {
	chatLog := immodels.ChatLog{
		ID:             msgId,
		ConversationId: data.ConversationId,
		SendId:         data.SendId,
		RecvId:         data.RecvId,
		ChatType:       data.ChatType,
		MsgFrom:        0,
		MsgType:        data.MType,
		MsgContent:     data.Content,
		SendTime:       data.SendTime,
	}

	// 将自己添加到已读中
	readRecords := bitmap.NewBitmap(0)
	readRecords.Set(data.SendId)
	chatLog.ReadRecords = readRecords.Export()
	err := m.svcCtx.ChatLogModel.Insert(ctx, &chatLog)
	if err != nil {
		return err
	}
	return m.svcCtx.ConversationModel.UpdateMsg(ctx, &chatLog)
}
