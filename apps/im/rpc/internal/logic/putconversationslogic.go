package logic

import (
	"context"
	"easy-chat/apps/im/immodels"
	"easy-chat/pkg/constants"
	"easy-chat/pkg/xerr"
	"github.com/pkg/errors"
	"time"

	"easy-chat/apps/im/rpc/im"
	"easy-chat/apps/im/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type PutConversationsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPutConversationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutConversationsLogic {
	return &PutConversationsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 更新用户会话，核心修改就是使用req发过来的读取量加上旧的总读取数量就是新的读取量
func (l *PutConversationsLogic) PutConversations(in *im.PutConversationsReq) (*im.PutConversationsResp, error) {
	data, err := l.svcCtx.ConversationsModel.FindByUserId(l.ctx, in.UserId)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "find conversations by userId error %v,req is %v", err, in.UserId)
	}

	if data.ConversationList == nil {
		data.ConversationList = make(map[string]*immodels.Conversation)
	}

	for id, conversation := range in.ConversationList {
		var oldTotal int
		if data.ConversationList[id] != nil {
			oldTotal = data.ConversationList[id].Total
		}
		// 更新data数据
		data.ConversationList[id] = &immodels.Conversation{
			ConversationId: id,
			ChatType:       constants.ChatType(conversation.ChatType),
			IsShow:         conversation.IsShow,
			Total:          oldTotal + int(conversation.Read), // 关键，使用req发过来的读取量加上旧的总读取数量就是新的读取量
			Seq:            conversation.Seq,
			UpdateAt:       time.Now(),
		}
	}
	err = l.svcCtx.ConversationsModel.Update(l.ctx, data)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "update conversations error %v,data is %v", err, data)
	}

	return &im.PutConversationsResp{}, nil
}
