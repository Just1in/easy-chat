package logic

import (
	"context"
	"easy-chat/pkg/xerr"
	"github.com/jinzhu/copier"
	"github.com/pkg/errors"

	"easy-chat/apps/social/rpc/internal/svc"
	"easy-chat/apps/social/rpc/social"

	"github.com/zeromicro/go-zero/core/logx"
)

type GroupListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGroupListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupListLogic {
	return &GroupListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GroupListLogic) GroupList(in *social.GroupListReq) (*social.GroupListResp, error) {

	groupMembers, err := l.svcCtx.GroupMembersModel.ListGroupsByUserId(l.ctx, in.UserId)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "list group memmber by userId failed, err:%v,req:%v", err, in.UserId)
	}

	groupIds := make([]string, 0, len(groupMembers))
	for _, groupMember := range groupMembers {
		groupIds = append(groupIds, groupMember.GroupId)
	}

	groups, err := l.svcCtx.GroupsModel.ListByIds(l.ctx, groupIds)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "list groups by groupIds failed, err:%v,req:%v", err, groupIds)
	}

	var resp []*social.Groups
	copier.Copy(&resp, groups)

	return &social.GroupListResp{
		List: resp,
	}, nil
}
