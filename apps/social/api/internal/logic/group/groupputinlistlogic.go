package group

import (
	"context"
	"easy-chat/apps/social/rpc/social"
	"github.com/jinzhu/copier"

	"easy-chat/apps/social/api/internal/svc"
	"easy-chat/apps/social/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GroupPutInListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 申请进群列表
func NewGroupPutInListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupPutInListLogic {
	return &GroupPutInListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GroupPutInListLogic) GroupPutInList(req *types.GroupPutInListRep) (resp *types.GroupPutInListResp, err error) {
	list, err := l.svcCtx.Social.GroupPutInList(l.ctx, &social.GroupPutInListReq{
		GroupId: req.GroupId,
	})
	if err != nil {
		return nil, err
	}

	var res []*types.GroupRequests
	copier.Copy(&res, list.List)

	return &types.GroupPutInListResp{
		List: res,
	}, nil
}
