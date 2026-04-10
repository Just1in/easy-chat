package logic

import (
	"context"
	"database/sql"
	"easy-chat/apps/social/rpc/internal/svc"
	"easy-chat/apps/social/rpc/social"
	"easy-chat/apps/social/socialmodels"
	"easy-chat/pkg/constants"
	"easy-chat/pkg/xerr"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/stores/sqlx"

	"github.com/zeromicro/go-zero/core/logx"
)

var (
	ErrGroupReqBeforePass   = xerr.NewMsg("请求已通过")
	ErrGroupReqBeforeRefuse = xerr.NewMsg("请求已拒绝")
)

type GroupPutInHandleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGroupPutInHandleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupPutInHandleLogic {
	return &GroupPutInHandleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GroupPutInHandleLogic) GroupPutInHandle(in *social.GroupPutInHandleReq) (*social.GroupPutInHandleResp, error) {

	groupReq, err := l.svcCtx.GroupRequestsModel.FindOne(l.ctx, uint64(in.GroupReqId))
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "find group request failed, err:%v,req:%v", err, in.GroupReqId)
	}
	switch constants.HandlerResult(groupReq.HandleResult.Int64) {
	case constants.PassHandlerResult:
		return nil, errors.WithStack(ErrGroupReqBeforePass)
	case constants.RefuseHandlerResult:
		return nil, errors.WithStack(ErrGroupReqBeforeRefuse)

	}

	groupReq.HandleResult = sql.NullInt64{
		Int64: int64(in.HandleResult),
		Valid: true,
	}

	err = l.svcCtx.GroupRequestsModel.Trans(l.ctx, func(ctx context.Context, session sqlx.Session) error {

		err = l.svcCtx.GroupRequestsModel.Update(ctx, session, groupReq)
		if err != nil {
			return errors.Wrapf(xerr.NewDBErr(), "update group request failed, err:%v,req:%v", err, groupReq)
		}

		if constants.HandlerResult(groupReq.HandleResult.Int64) != constants.PassHandlerResult {
			return nil
		}

		member := &socialmodels.GroupMembers{
			GroupId:   in.GroupId,
			UserId:    groupReq.ReqId,
			RoleLevel: int64(constants.AtLargeGroupRoleLevel),
			JoinSource: sql.NullInt64{
				Int64: groupReq.JoinSource.Int64,
				Valid: true,
			},
			InviterUid: sql.NullString{
				String: groupReq.InviterUserId.String,
				Valid:  true,
			},
			OperatorUid: sql.NullString{
				String: in.HandleUid,
				Valid:  true,
			},
		}

		_, err = l.svcCtx.GroupMembersModel.Insert(l.ctx, session, member)
		if err != nil {
			return errors.Wrapf(xerr.NewDBErr(), "insert group member failed, err:%v,req:%v", err, member)
		}
		return nil
	})

	// 不通过则不用返回群id
	if constants.HandlerResult(groupReq.HandleResult.Int64) != constants.PassHandlerResult {
		return &social.GroupPutInHandleResp{}, nil
	}

	return &social.GroupPutInHandleResp{
		GroupId: in.GroupId,
	}, nil
}
