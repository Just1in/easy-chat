package friend

import (
	"context"
	"easy-chat/apps/social/rpc/socialclient"
	"easy-chat/pkg/constants"
	"easy-chat/pkg/ctxdata"

	"easy-chat/apps/social/api/internal/svc"
	"easy-chat/apps/social/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type FriendOnlineLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取好友在线情况
func NewFriendOnlineLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FriendOnlineLogic {
	return &FriendOnlineLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FriendOnlineLogic) FriendOnline(req *types.FriendOnlineReq) (resp *types.FriendOnlineResp, err error) {
	uid := ctxdata.GetUId(l.ctx)
	friendList, err := l.svcCtx.Social.FriendList(l.ctx, &socialclient.FriendListReq{
		UserId: uid,
	})
	if err != nil || len(friendList.List) == 0 {
		return &types.FriendOnlineResp{}, err
	}

	// 在缓存中查询好友在线信息
	uids := make([]string, 0, len(friendList.List))
	for _, friend := range friendList.List {
		uids = append(uids, friend.FriendUId)
	}

	// 在线的都在缓存的map中
	onlines, err := l.svcCtx.Redis.HgetallCtx(l.ctx, constants.REDIS_ONLINE_USER)
	if err != nil {
		return &types.FriendOnlineResp{}, err
	}

	resOnlineList := make(map[string]bool, len(uids))
	for _, uid := range uids {
		if _, ok := onlines[uid]; ok {
			resOnlineList[uid] = true
		} else {
			resOnlineList[uid] = false
		}
	}

	return &types.FriendOnlineResp{
		OnlineList: resOnlineList,
	}, nil
}
