package logic

import (
	"context"
	"database/sql"
	"easy-chat/apps/social/socialmodels"
	"easy-chat/pkg/wuid"
	"easy-chat/pkg/xerr"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/stores/sqlx"

	"easy-chat/apps/social/rpc/internal/svc"
	"easy-chat/apps/social/rpc/social"

	"github.com/zeromicro/go-zero/core/logx"
)

type GroupCreateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGroupCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupCreateLogic {
	return &GroupCreateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 群业务：创建群、修改群、群公告、申请群、用户群列表、群成员、群退出等
func (l *GroupCreateLogic) GroupCreate(in *social.GroupCreateReq) (*social.GroupCreateResp, error) {

	res := socialmodels.Groups{
		Id:   wuid.GenUid(l.svcCtx.Config.Mysql.DataSource),
		Name: in.Name,
		Icon: in.Icon,
		Status: sql.NullInt64{
			Int64: int64(in.Status),
			Valid: true,
		},
		CreatorUid: in.CreatorUid,
		IsVerify:   false,
	}

	err := l.svcCtx.GroupsModel.Trans(l.ctx, func(ctx context.Context, session sqlx.Session) error {

		_, err := l.svcCtx.GroupsModel.Insert(ctx, session, &res)
		if err != nil {
			return errors.Wrapf(xerr.NewDBErr(), "insert groups failed, err:%v,req:%v", err, res)
		}

		member := socialmodels.GroupMembers{
			GroupId:   res.Id,
			UserId:    res.CreatorUid,
			RoleLevel: 0,
		}

		_, err = l.svcCtx.GroupMembersModel.Insert(ctx, session, &member)
		if err != nil {
			return errors.Wrapf(xerr.NewDBErr(), "insert group members failed, err:%v,req:%v", err, member)
		}

		return nil
	})

	return &social.GroupCreateResp{
		Id: res.Id,
	}, err
}
