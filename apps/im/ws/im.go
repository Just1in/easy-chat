package main

import (
	"easy-chat/apps/im/ws/internal/config"
	"easy-chat/apps/im/ws/internal/handler"
	"easy-chat/apps/im/ws/internal/svc"
	"easy-chat/apps/im/ws/websocket"
	"flag"
	"fmt"
	"github.com/zeromicro/go-zero/core/conf"
	"time"
)

var configFlag = flag.String("f", "etc/dev/im.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFlag, &c)

	// 设置go-zero的日志、监听
	if err := c.SetUp(); err != nil { //serviceConf的SetUp函数
		panic(err)
	}

	ctx := svc.NewServiceContext(c)
	// 新建服务器，使用自定义的jwt鉴权
	server := websocket.NewServer(c.ListenOn,
		websocket.WithServerAuthenticaition(handler.NewJwtAuth(ctx)),
		websocket.WithServerMaxConnectionIdle(5*time.Minute),
		websocket.WithServerACK(websocket.NoAck),
	)
	defer server.Stop()

	// 注册路由
	handler.RegisterHandlers(server, ctx)

	// 启动websocket
	fmt.Printf("websocket start, listening on %s...\n", c.ListenOn)
	server.Start()
}
