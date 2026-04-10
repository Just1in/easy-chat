package logic

import (
	"easy-chat/apps/user/rpc/internal/config"
	"easy-chat/apps/user/rpc/internal/svc"
	"github.com/zeromicro/go-zero/core/conf"
)

var srvCtx *svc.ServiceContext

func init() {
	var c config.Config
	conf.MustLoad("../../etc/dev/user.yaml", &c)
	srvCtx = svc.NewServiceContext(c)

}
