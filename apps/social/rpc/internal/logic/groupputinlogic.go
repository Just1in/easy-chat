package logic

import (
	"context"
	"database/sql"
	"easy-chat/apps/social/socialmodels"
	"easy-chat/pkg/constants"
	"easy-chat/pkg/xerr"
	"github.com/pkg/errors"
	"time"

	"easy-chat/apps/social/rpc/internal/svc"
	"easy-chat/apps/social/rpc/social"

	"github.com/zeromicro/go-zero/core/logx"
)

type GroupPutInLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGroupPutInLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupPutInLogic {
	return &GroupPutInLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GroupPutInLogic) GroupPutIn(in *social.GroupPutInReq) (*social.GroupPutInResp, error) {

	// 1. 检查是否已经在群里
	member, err := l.svcCtx.GroupMembersModel.FindByGroupIdAndUserId(l.ctx, in.GroupId, in.ReqId)
	if err != nil && err != socialmodels.ErrNotFound {
		return nil, errors.Wrapf(xerr.NewDBErr(), "find group member by groupId and userId failed, err:%v,groupId:%v,userId:%v", err, in.GroupId, in.ReqId)
	}
	if member != nil {
		return &social.GroupPutInResp{}, nil
	}

	// 2. 检查是否已经提交过申请
	request, err := l.svcCtx.GroupRequestsModel.FindByGroupIdAndReqId(l.ctx, in.GroupId, in.ReqId)
	if err != nil && err != socialmodels.ErrNotFound {
		return nil, errors.Wrapf(xerr.NewDBErr(), "find group request by groupId and reqId failed, err:%v,groupId:%v,reqId:%v", err, in.GroupId, in.ReqId)
	}
	if request != nil {
		return &social.GroupPutInResp{}, nil
	}

	/**
		加群规则：
		普通用户申请 ： 如果群无验证直接进入
		群成员邀请： 如果群无验证直接进入
	 	群管理员/群创建者邀请：直接进入群
	*/
	// 3. 检查这个群是否需要验证，不需要则直接添加群成员，需要则验证加群方式，或检查是否是管理员邀请的

	groupReq := socialmodels.GroupRequests{
		ReqId:   in.ReqId,
		GroupId: in.GroupId,
		ReqMsg: sql.NullString{
			String: in.ReqMsg,
			Valid:  true,
		},
		ReqTime: sql.NullTime{
			Time:  time.Unix(in.ReqTime, 0),
			Valid: true,
		},
		JoinSource: sql.NullInt64{
			Int64: int64(in.JoinSource),
			Valid: true,
		},
		InviterUserId: sql.NullString{
			String: in.InviterUid,
			Valid:  true,
		},
		HandleResult: sql.NullInt64{
			Int64: int64(constants.NoHandlerResult),
			Valid: true,
		},
	}

	// 检查群是否需要验证
	group, err := l.svcCtx.GroupsModel.FindOne(l.ctx, in.GroupId)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "find group by id failed, err:%v,req:%v", err, in.GroupId)
	}

	if group.IsVerify == false {
		// 先添加加群请求，如果成功了再添加成员到群里，其实应该用事务去做
		err = l.createGroupReq(&groupReq, true)
		if err != nil {
			return nil, err
		}
		err = l.createGroupMember(in)
		if err != nil {
			return nil, err
		}
		return &social.GroupPutInResp{
			GroupId: in.GroupId,
		}, nil
	}

	// 验证是否是自己申请加群的
	if constants.GroupJoinSource(in.JoinSource) == constants.PutInGroupJoinSource {
		err = l.createGroupReq(&groupReq, false)
		if err != nil {
			return nil, err
		}
		return &social.GroupPutInResp{}, nil
	}

	inviter, err := l.svcCtx.GroupMembersModel.FindByGroupIdAndUserId(l.ctx, in.GroupId, in.InviterUid)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "find group inviter failed, err:%v,req:%v", err, in.InviterUid)
	}

	// 验证是否是群主或管理员拉的
	if constants.GroupRoleLevel(inviter.RoleLevel) == constants.ManagerGroupRoleLevel ||
		constants.GroupRoleLevel(inviter.RoleLevel) == constants.CreatorGroupRoleLevel {

		groupReq.HandleUserId = sql.NullString{
			String: in.InviterUid,
			Valid:  true,
		}

		err = l.createGroupReq(&groupReq, true)
		if err != nil {
			return nil, err
		}
		err = l.createGroupMember(in)
		if err != nil {
			return nil, err
		}
		return &social.GroupPutInResp{
			GroupId: in.GroupId,
		}, nil
	}

	// 虽然是被拉的，但不是官拉的，还需要验证
	err = l.createGroupReq(&groupReq, false)
	if err != nil {
		return nil, err
	}
	return &social.GroupPutInResp{
		GroupId: groupReq.GroupId,
	}, nil
}

// 只用于创建group Request
func (l *GroupPutInLogic) createGroupReq(req *socialmodels.GroupRequests, isPass bool) error {
	if isPass {
		req.HandleResult = sql.NullInt64{
			Int64: int64(constants.PassHandlerResult),
			Valid: true,
		}
	}

	_, err := l.svcCtx.GroupRequestsModel.Insert(l.ctx, req)
	if err != nil {
		return errors.Wrapf(xerr.NewDBErr(), "insert group request failed, err:%v,req:%v", err, req)
	}

	return nil
}

// 只有被群主\管理员邀请，或者加群不需要验证的情况才能直接创建新成员
func (l *GroupPutInLogic) createGroupMember(in *social.GroupPutInReq) error {

	member := &socialmodels.GroupMembers{
		GroupId:   in.GroupId,
		UserId:    in.ReqId,
		RoleLevel: int64(constants.AtLargeGroupRoleLevel),
		JoinSource: sql.NullInt64{
			Int64: int64(in.JoinSource),
			Valid: true,
		},
		InviterUid: sql.NullString{
			String: in.InviterUid,
			Valid:  true,
		},
		OperatorUid: sql.NullString{
			String: in.InviterUid,
			Valid:  true,
		},
	}

	_, err := l.svcCtx.GroupMembersModel.Insert(l.ctx, nil, member)
	if err != nil {
		return errors.Wrapf(xerr.NewDBErr(), "insert group member failed, err:%v,req:%v", err, member)
	}

	return nil
}
