package user

import (
	"easy-chat/apps/im/ws/internal/svc"
	"easy-chat/apps/im/ws/websocket"
)

// 获取所有在线用户
func OnLine(svc *svc.ServiceContext) websocket.HandlerFunc {
	return func(srv *websocket.Server, conn *websocket.Conn, msg *websocket.Message) {
		// 获取所有用户id
		uids := srv.GetUsers()

		user := srv.GetUsers(conn)
		err := srv.Send(websocket.NewMessage(user[0], uids), conn)
		if err != nil {
			srv.Info("err", err)
		}
	}
}
