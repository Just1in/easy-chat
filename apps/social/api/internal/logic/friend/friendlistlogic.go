package friend

import (
	"context"
	"easy-chat/apps/social/api/internal/svc"
	"easy-chat/apps/social/api/internal/types"
	"easy-chat/apps/social/rpc/socialclient"
	"easy-chat/apps/user/rpc/userclient"
	"easy-chat/pkg/ctxdata"
	"github.com/zeromicro/go-zero/core/logx"
)

type FriendListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 好友列表
func NewFriendListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FriendListLogic {
	return &FriendListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FriendListLogic) FriendList(req *types.FriendListReq) (resp *types.FriendListResp, err error) {

	list, err := l.svcCtx.Social.FriendList(l.ctx, &socialclient.FriendListReq{
		UserId: ctxdata.GetUId(l.ctx),
	})

	if err != nil {
		return &types.FriendListResp{}, err
	}

	if len(list.List) == 0 {
		return &types.FriendListResp{}, nil
	}

	// ------ 因为rpc中定义的Friend和api中定义的Friend字段不符合，因此还得在User中查询用户信息 ---------

	// 记录所有user的id
	uids := make([]string, 0, len(list.List))
	for _, v := range list.List {
		uids = append(uids, v.FriendUId)
	}

	// 查询所有user的具体信息
	userList, err := l.svcCtx.User.FindUser(l.ctx, &userclient.FindUserReq{
		Ids: uids,
	})

	if err != nil {
		return &types.FriendListResp{}, err
	}

	// 把user具体信息复制到resp的List中
	res := make([]*types.Friends, 0, len(list.List))

	//list和userList中的user顺序不一定相同，需要重新匹配
	friendInfo := make(map[string]*userclient.UserEntity, len(userList.User))
	for _, v := range userList.User {
		friendInfo[v.Id] = v
	}

	for _, v := range list.List {
		//必须先新建一个friend，不能直接给res[i]赋值，res里边的Friends类还没初始化，赋值就越界了
		friend := &types.Friends{
			Id:        v.Id,
			FriendUid: v.FriendUId,
		}

		if u, ok := friendInfo[v.FriendUId]; ok {
			friend.Nickname = u.Nickname
			friend.Avatar = u.Avatar
		}

		res = append(res, friend)
	}

	return &types.FriendListResp{
		List: res,
	}, nil
}
