package user

import (
	"context"
	"easy-chat/apps/user/rpc/user"
	"easy-chat/pkg/ctxdata"
	"github.com/jinzhu/copier"

	"easy-chat/apps/user/api/internal/svc"
	"easy-chat/apps/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取用户信息
func NewDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DetailLogic {
	return &DetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DetailLogic) Detail(req *types.UserInfoReq) (resp *types.UserInfoResp, err error) {

	uid := ctxdata.GetUId(l.ctx)

	userInfoResp, err := l.svcCtx.User.GetUserInfo(l.ctx, &user.GetUserInfoReq{
		Id: uid,
	})

	if err != nil {
		return nil, err
	}

	// 直接用rpc的GetUserInfoResp赋值给api的UserInfoResp是不行的，因为这两个结构体中的字段名称不同
	// 但是他们的字段Info和User代表的结构体中的字段名称是一样的，可以赋值
	var res types.User
	copier.Copy(&res, userInfoResp.User)
	return &types.UserInfoResp{
		Info: res,
	}, nil
}
