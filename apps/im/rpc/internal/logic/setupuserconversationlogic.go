package logic

import (
	"context"
	"easy-chat/apps/im/immodels"
	"easy-chat/apps/im/rpc/im"
	"easy-chat/apps/im/rpc/internal/svc"
	"easy-chat/pkg/constants"
	"easy-chat/pkg/wuid"
	"easy-chat/pkg/xerr"
	"github.com/pkg/errors"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetUpUserConversationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSetUpUserConversationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetUpUserConversationLogic {
	return &SetUpUserConversationLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 建立会话: 群聊, 私聊
func (l *SetUpUserConversationLogic) SetUpUserConversation(in *im.SetUpUserConversationReq) (*im.SetUpUserConversationResp, error) {

	switch constants.ChatType(in.ChatType) {
	case constants.SingleChatType:
		conversationId := wuid.CombineId(in.SendId, in.RecvId)
		// 验证是否已经创建过会话了
		conversation, err := l.svcCtx.ConversationModel.FindOne(l.ctx, conversationId)
		if err != nil {
			if err == immodels.ErrNotFound {
				// 建立会话
				data := &immodels.Conversation{
					ConversationId: conversationId,
					ChatType:       constants.SingleChatType,
					UpdateAt:       time.Now(),
					CreateAt:       time.Now(),
				}
				err = l.svcCtx.ConversationModel.Insert(l.ctx, data)
				if err != nil {
					return nil, errors.Wrapf(xerr.NewDBErr(), "Conversation.Insert error %v,req is %v", err, data)
				}
			} else {
				return nil, errors.Wrapf(xerr.NewDBErr(), "Conversation.FindOne error %v,req is %v", err, conversationId)
			}
		} else if conversation != nil {
			return nil, nil
		}
		// 建立或更新用户会话
		err = l.setUpUserConversation(conversationId, in.SendId, in.RecvId, constants.SingleChatType, true)
		if err != nil {
			return nil, err
		}
		// 被动方不会展示过了，因为这只是建立对话了，被动方不会显示在列表中，真发了消息才显示
		err = l.setUpUserConversation(conversationId, in.RecvId, in.SendId, constants.SingleChatType, false)
		if err != nil {
			return nil, err
		}
	case constants.GroupChatType:
		// 会话id设置为群id
		err := l.setUpUserConversation(in.RecvId, in.SendId, in.RecvId, constants.GroupChatType, true)
		if err != nil {
			return nil, err
		}
	}

	return &im.SetUpUserConversationResp{}, nil
}

// 建立用户双方会话
func (l *SetUpUserConversationLogic) setUpUserConversation(conversationId, userId, recvId string, chatType constants.ChatType, isShow bool) error {
	// 获取该会话
	conversations, err := l.svcCtx.ConversationsModel.FindByUserId(l.ctx, userId)
	if err != nil {
		if err == immodels.ErrNotFound {
			conversations = &immodels.Conversations{
				ID:               primitive.NewObjectID(),
				UserId:           userId,
				ConversationList: make(map[string]*immodels.Conversation),
				UpdateAt:         time.Now(),
				CreateAt:         time.Now(),
			}
		} else {
			return errors.Wrapf(xerr.NewDBErr(), "ConversationsModel.FindByUserId error %v,req is %v", err, userId)
		}
	}
	// 更新会话记录
	// 检测是否已经建立过此会话
	if _, ok := conversations.ConversationList[conversationId]; ok {
		return nil
	}

	conversations.ConversationList[conversationId] = &immodels.Conversation{
		ConversationId: conversationId,
		ChatType:       constants.SingleChatType,
		IsShow:         isShow,
		UpdateAt:       time.Now(),
		CreateAt:       time.Now(),
	}

	// 更新数据，如果不存在则会新建一条数据
	err = l.svcCtx.ConversationsModel.Update(l.ctx, conversations)
	if err != nil {
		return errors.Wrapf(xerr.NewDBErr(), "ConversationsModel.Update error %v,req is %v", err, conversations)
	}
	return nil
}
