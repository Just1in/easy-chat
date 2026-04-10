package svc

import (
	"easy-chat/apps/user/models"
	"easy-chat/apps/user/rpc/internal/config"
	"easy-chat/pkg/constants"
	"easy-chat/pkg/ctxdata"
	"easy-chat/pkg/wuid"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"time"
)

type ServiceContext struct {
	Config config.Config
	models.UsersModel
	*redis.Redis
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 🚀 在服务刚启动，没有任何并发请求的时候，就强制把发号器初始化好
	wuid.Init(c.Mysql.DataSource)

	sqlConn := sqlx.NewMysql(c.Mysql.DataSource)
	db, err := sqlConn.RawDB()
	if err == nil {
		db.SetMaxOpenConns(1000) // 🚀 必须大于你的压测并发数 500
		db.SetMaxIdleConns(500)
	}

	return &ServiceContext{
		Config:     c,
		Redis:      redis.MustNewRedis(c.Redisx),
		UsersModel: models.NewUsersModel(sqlConn, c.Cache),
	}
}

// kafka向websocket推送消息也需要鉴权，同样使用jwt鉴权，存储在redis中
func (svc *ServiceContext) SetRootToken() error {
	// 生成jwt
	systemToken, err := ctxdata.GenJwtToken(svc.Config.Jwt.AccessSecret, time.Now().Unix(), 99999999, constants.SYSTEM_ROOT_UID)
	if err != nil {
		return err
	}

	// 存在redis中
	return svc.Redis.Set(constants.REDIS_SYSTEM_ROOT_TOKEN, systemToken)
}
