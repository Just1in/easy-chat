package group

import (
	"context"
	"easy-chat/apps/social/api/internal/svc"
	"easy-chat/apps/social/api/internal/types"
	"easy-chat/apps/social/rpc/socialclient"
	"easy-chat/pkg/constants"

	"github.com/zeromicro/go-zero/core/logx"
)

type GroupOnlineLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取群好友在线情况
func NewGroupOnlineLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupOnlineLogic {
	return &GroupOnlineLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GroupOnlineLogic) GroupOnline(req *types.GroupUserOnlineReq) (resp *types.GroupUserOnlineResp, err error) {
	groupUsersList, err := l.svcCtx.Social.GroupUsers(l.ctx, &socialclient.GroupUsersReq{
		GroupId: req.GroupId,
	})
	if err != nil || len(groupUsersList.List) == 0 {
		return &types.GroupUserOnlineResp{}, err
	}

	uids := make([]string, 0, len(groupUsersList.List))
	for _, friend := range groupUsersList.List {
		uids = append(uids, friend.UserId)
	}

	onlines, err := l.svcCtx.Redis.HgetallCtx(l.ctx, constants.REDIS_ONLINE_USER)
	if err != nil {
		return &types.GroupUserOnlineResp{}, err
	}

	resOnlineList := make(map[string]bool, len(uids))
	for _, uid := range uids {
		if _, ok := onlines[uid]; ok {
			resOnlineList[uid] = true
		} else {
			resOnlineList[uid] = false
		}
	}

	return &types.GroupUserOnlineResp{
		OnlineList: resOnlineList,
	}, nil
}
