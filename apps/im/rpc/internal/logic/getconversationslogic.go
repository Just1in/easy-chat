package logic

import (
	"context"
	"easy-chat/apps/im/immodels"
	"easy-chat/pkg/xerr"
	"github.com/jinzhu/copier"
	"github.com/pkg/errors"

	"easy-chat/apps/im/rpc/im"
	"easy-chat/apps/im/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetConversationsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetConversationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetConversationsLogic {
	return &GetConversationsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取用户会话
func (l *GetConversationsLogic) GetConversations(in *im.GetConversationsReq) (*im.GetConversationsResp, error) {

	// 1.根据用户id查询用户个人会话列表，这里查询出的map中的会话不是最新的，是上次读取完的结果，其实就是用户角度的进度
	data, err := l.svcCtx.ConversationsModel.FindByUserId(l.ctx, in.UserId)
	if err != nil {
		// 这是正常情况，就是用户还没有建立任何会话的情况
		if err == immodels.ErrNotFound {
			return &im.GetConversationsResp{}, nil
		}
		return nil, errors.Wrapf(xerr.NewDBErr(), "find conversations by userId error %v,req is %v", err, in.UserId)
	}
	res := &im.GetConversationsResp{}
	copier.Copy(res, data)

	// 2.根据会话列表，查询最新会话记录，这里是系统角度的进度
	ids := make([]string, 0, len(data.ConversationList))
	for _, conversation := range data.ConversationList {
		ids = append(ids, conversation.ConversationId)
	}

	conversations, err := l.svcCtx.ConversationModel.ListByConversationIds(l.ctx, ids)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "find conversation by conversationIds error %v,req is %v", err, ids)
	}
	// 3.用新旧会话信息对比，给前端显示出需要的内容，并不更新数据库
	for _, conversation := range conversations {
		if _, ok := res.ConversationList[conversation.ConversationId]; !ok {
			continue
		}
		total := res.ConversationList[conversation.ConversationId].Total
		// 用户会话聊天数小于公共会话总聊天数表明有未读取到的消息，也就是离线消息
		if total < int32(conversation.Total) {
			// ====== 这里不会修改数据库，只是把消息相关信息返回回去 ======
			// 新的总消息量
			res.ConversationList[conversation.ConversationId].Total = int32(conversation.Total)
			// 未读消息数量
			res.ConversationList[conversation.ConversationId].ToRead = int32(conversation.Total) - total
			// 更新当前会话为显示状态，这里的显示指的是消息列表中显示，因为有的用户可能把会话从列表中删除了，因此需要重新显示
			res.ConversationList[conversation.ConversationId].IsShow = true
		}
	}

	return res, nil
}
