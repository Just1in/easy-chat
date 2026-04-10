package main

import (
	"easy-chat/apps/user/api/internal/config"
	"easy-chat/apps/user/api/internal/handler"
	"easy-chat/apps/user/api/internal/svc"
	"easy-chat/pkg/configserver"
	"easy-chat/pkg/resultx"
	"flag"
	"fmt"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
	"log"
	"os"
	"syscall"
)

var configFile = flag.String("f", "etc/dev/user.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config

	// 配置 configserver 的回调函数，使其只负责触发进程关闭
	err := configserver.NewConfigServer(*configFile, configserver.NewSail(&configserver.Config{
		ETCDEndpoints:  "192.168.47.129:3379",
		ProjectKey:     "98c6f2c2287f4c73cea3d40ae7ec3ff2",
		Namespace:      "user",
		Configs:        "user-api.yaml",
		ConfigFilePath: "etc/conf",
		LogLevel:       "DEBUG",
	})).MustLoad(&c, func(bytes []byte) error {
		log.Println("Configuration changed, initiating graceful shutdown of the process by sending SIGTERM...")
		// 获取当前进程
		p, err := os.FindProcess(os.Getpid())
		if err != nil {
			// 如果找不到进程，这很奇怪，但最好直接 panic
			panic(fmt.Sprintf("why can't find myself by pid %d: %v", os.Getpid(), err))
		}

		// 给自己发送 SIGTERM 信号
		// 这将会被 go-zero 的 signal listener 捕获，并触发真正的 gracefulStop 流程
		if err := p.Signal(syscall.SIGTERM); err != nil {
			// 如果发送信号失败，也直接 panic
			panic(fmt.Sprintf("failed to send SIGTERM to myself: %v", err))
		}

		return nil
	})
	if err != nil {
		panic(err)
	}

	// 直接在主 goroutine 运行服务
	// 当 proc.WrapUp() 被调用时，下面的 server.Start() 会返回
	// 然后 main 函数会结束，整个进程就会正常退出
	Run(c)

	log.Println("Process has shut down gracefully.")
}

func Run(c config.Config) {
	server := rest.MustNewServer(c.RestConf, rest.WithCors())
	defer server.Stop()
	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	httpx.SetErrorHandlerCtx(resultx.ErrHandler(c.Name))
	httpx.SetOkHandler(resultx.OkHandler)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start() // 阻塞在这里，直到收到关闭信号
}
