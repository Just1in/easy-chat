/*
$$$
最核心的文件，这里构建了websocket服务器的核心功能
ServeWs
*/

package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/threading"
	"net/http"
	"sync"
	"time"
)

type AckType int

const (
	NoAck AckType = iota
	OnlyAck
	RigorAck
)

func (t AckType) ToString() string {
	switch t {
	case OnlyAck:
		return "OnlyAck"
	case RigorAck:
		return "RigorAck"
	}
	return "NoAck"
}

type Server struct {
	routes   map[string]HandlerFunc
	addr     string
	upgrader websocket.Upgrader
	logx.Logger

	// map防止并发错误需要读写锁
	sync.RWMutex
	connToUser map[*Conn]string
	userToConn map[string]*Conn

	authenticaition Authenticaition
	pattern         string

	opt *serverOption

	*threading.TaskRunner // gozero提供的用于并发执行的类，使用chan来控制并发
}

func NewServer(addr string, opts ...ServerOptions) *Server {
	option := newServerOption(opts...)
	return &Server{
		routes: make(map[string]HandlerFunc),
		addr:   addr,
		upgrader: websocket.Upgrader{
			// 处理跨域问题
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		Logger:          logx.WithContext(context.Background()),
		connToUser:      make(map[*Conn]string),
		userToConn:      make(map[string]*Conn),
		authenticaition: option.Authenticaition,
		pattern:         option.pattern,
		opt:             option,
		TaskRunner:      threading.NewTaskRunner(option.concurrency),
	}
}

// 基于目标userId进行发送
func (s *Server) SendByUserId(msg interface{}, sendIds ...string) error {
	if len(sendIds) == 0 {
		return nil
	}

	return s.Send(msg, s.GetConns(sendIds...)...)
}

// 基础发送消息方法
func (s *Server) Send(msg interface{}, conns ...*Conn) error {
	if len(conns) == 0 {
		return nil
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	for _, conn := range conns {
		if err = conn.WriteMessage(websocket.TextMessage, data); err != nil {
			return err
		}
	}
	return nil
}

// 添加路由
func (s *Server) AddRoutes(rs []Route) {
	for _, route := range rs {
		s.routes[route.Method] = route.Handler
	}
}

func (s *Server) addConn(conn *Conn, req *http.Request) {
	userId := s.authenticaition.UserId(req)

	s.RLock()
	oldConn := s.userToConn[userId]
	s.RUnlock()

	// 1. 先在锁外面关闭旧连接（防并发顶号）
	if oldConn != nil {
		s.Close(oldConn)
	}

	// 2. 然后再加锁执行状态修改
	s.Lock()
	defer s.Unlock()

	// 为了极致安全，再次检查是否在加锁瞬间又有新连接进来被我们覆盖了
	// （此时如果有，只能直接替换，千万不能在这里再调 s.Close 了）

	s.connToUser[conn] = userId
	s.userToConn[userId] = conn
}

func (s *Server) GetConn(userId string) *Conn {
	// 加读锁
	s.RLock()
	defer s.RUnlock()

	if conn, ok := s.userToConn[userId]; ok {
		return conn
	}
	return nil
}

func (s *Server) GetConns(uids ...string) []*Conn {
	if len(uids) == 0 {
		return nil
	}

	// 加读锁
	s.RLock()
	defer s.RUnlock()

	res := make([]*Conn, 0, len(uids))

	for _, uid := range uids {
		if conn, ok := s.userToConn[uid]; ok {
			res = append(res, conn)
		}
	}
	return res
}

func (s *Server) GetUsers(conns ...*Conn) []string {
	// 加读锁
	s.RLock()
	defer s.RUnlock()

	var res []string

	if len(conns) == 0 {
		res = make([]string, 0, len(s.connToUser))
		for _, user := range s.connToUser {
			res = append(res, user)
		}
	} else {
		res = make([]string, 0, len(conns))
		for _, conn := range conns {
			res = append(res, s.connToUser[conn])
		}
	}
	return res
}

// 关闭连接并且在哈希表中删除
func (s *Server) Close(conn *Conn) {
	s.Lock()
	defer s.Unlock()

	uid := s.connToUser[conn]
	// 如果连接已被关闭
	if uid == "" {
		return
	}

	delete(s.connToUser, conn)
	delete(s.userToConn, uid)
	conn.Close()
}

func (s *Server) Start() {
	http.HandleFunc(s.pattern, s.ServeWs)
	s.Info(http.ListenAndServe(s.addr, nil))
}

// 总体流程：1.升级http   2.创建协程处理单个连接，另外要把这个连接添加到map   3.defer捕捉错误，防止程序停止
func (s *Server) ServeWs(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if err := recover(); err != nil {
			s.Errorf("websocket handler recover error: %v", err)
		}
	}()

	// 升级http
	//conn, err := s.upgrader.Upgrade(w, r, nil)
	//if err != nil {
	//	s.Errorf("Websocket server upgrade error: %v", err)
	//	return
	//}
	conn := NewConn(s, w, r)
	if conn == nil {
		return
	}

	// 鉴权
	if !s.authenticaition.Auth(w, r) {
		s.Send(&Message{
			FrameType: FrameData,
			Data:      "不具备访问权限",
		}, conn)
		conn.Close()
		return
	}

	// 添加连接
	s.addConn(conn, r)

	// 每个连接都是一个协程
	go s.handlerConn(conn)
}

// $$$处理客户端发送来的消息
func (s *Server) handlerConn(conn *Conn) {
	//给Uid赋值
	uids := s.GetUsers(conn)
	conn.Uid = uids[0]

	// 处理任务
	go s.handleWrite(conn)

	// 需要ack的都要开readAck协程，每次都要读取ack信息的
	if s.isAck(nil) {
		go s.readAck(conn)
	}

	for {
		// 1.获取请求消息
		_, msg, err := conn.ReadMessage()
		if err != nil {
			s.Errorf("websocket read message error: %v", err)
			conn.Close()
			return
		}

		// 2.解出json数据
		var message Message
		err = json.Unmarshal(msg, &message)
		if err != nil {
			s.Errorf("websocket json unmarshal message error: %v, msg: %v", err, msg)
			conn.Close()
			return
		}

		// 3.判断消息是否需要确认
		if s.isAck(&message) {
			// 消息需要进行ACK，将其添加到ack队列中
			s.Infof("conn message read ack msg: %v", message)
			conn.appendMsgMq(&message)
		} else {
			// 消息不用ACK则直接添加到chan直接处理掉
			conn.message <- &message
		}

	}
}

func (s *Server) isAck(message *Message) bool {
	if message == nil {
		return s.opt.ack != NoAck
	}
	return s.opt.ack != NoAck && message.FrameType != FrameNoAck
}

// 接收消息处理Ack，逻辑有点像tcp三次握手
func (s *Server) readAck(conn *Conn) {
	for {
		// 非阻塞检查，检查是否连接已停止，连接没信号则进入default退出
		// 如果没有default分支则会一直阻塞，直到conn.done读到数据或通道关闭
		select {
		case <-conn.done:
			s.Infof("websocket read ack conn closed,uid is ", conn.Uid)
			return
		default:

		}

		conn.messageMu.Lock()
		// ---- 读取队列为空时先休眠跳过 ------
		if len(conn.readMessage) == 0 {
			conn.messageMu.Unlock()
			time.Sleep(100 * time.Microsecond)
			continue
		}

		// ---- 队列有数据，读取最新的消息 ----
		message := conn.readMessage[0]

		switch s.opt.ack {
		case OnlyAck:
			// 直接返回ack
			s.Send(&Message{
				Id:        message.Id,
				FrameType: FrameAck,
				AckSeq:    message.AckSeq + 1,
			}, conn)
			conn.readMessage = conn.readMessage[1:]
			conn.messageMu.Unlock()
			// chan通知处理该消息
			conn.message <- message
		case RigorAck:
			// 1.服务器还未确认
			if message.AckSeq == 0 {
				conn.readMessage[0].AckSeq++
				conn.readMessage[0].ackTime = time.Now()
				s.Send(&Message{
					Id:        message.Id,
					FrameType: FrameAck,
					AckSeq:    conn.readMessage[0].AckSeq,
				}, conn)
				s.Infof("message ack RigorAck send messageId is %v,seq is %v,time is %v", message.Id, conn.readMessage[0].AckSeq, conn.readMessage[0].ackTime)
				conn.messageMu.Unlock()
				continue
			}

			// 2.服务器已经确认，查看客户端的最新消息
			// 2.1 客户端已经确认
			m := conn.readMessageSeq[message.Id]
			if m.AckSeq > message.AckSeq {
				// 完成确认
				conn.readMessage = conn.readMessage[1:]
				conn.messageMu.Unlock()
				conn.message <- message
				s.Infof("message ack RigorAck success ack, messageId is %v", message.Id)
				continue
			}

			// 2.2 客户端没有确认，考虑服务器这条消息是否超时
			// 1.超时则表明这条消息作废
			val := s.opt.ackTimeout - time.Since(message.ackTime)
			if !message.ackTime.IsZero() && val < 0 {
				delete(conn.readMessageSeq, message.Id)
				conn.readMessage = conn.readMessage[1:]
				conn.messageMu.Unlock()
				continue
			}
			sync.Map{}
			// 2.没超时则重新给客户端进行发送
			conn.messageMu.Unlock()
			s.Send(&Message{
				Id:        message.Id,
				FrameType: FrameAck,
				AckSeq:    message.AckSeq,
			}, conn)
			time.Sleep(3 * time.Second)
		}
	}
}

// 真正处理消息的函数，管消息的路由和心跳机制等
func (s *Server) handleWrite(conn *Conn) {
	for {
		select {
		case <-conn.done:
			return
		case message := <-conn.message:
			switch message.FrameType {
			case FramePing: //心跳检测不需要返回实际数据
				s.Send(&Message{FrameType: FramePing}, conn)
			case FrameData: //实际数据处理
				// 根据method分发路由并执行
				if handler, ok := s.routes[message.Method]; ok {
					s.TaskRunner.Schedule(func() {
						handler(s, conn, message)
					})
				} else {
					s.Send(&Message{
						FrameType: FrameData,
						Data:      fmt.Sprintf("不存在执行方法: %v", message.Method),
					}, conn)
				}
			}
			// 在处理完之后再删除map中的Message.Id，防止在readAck和handleWrite之间重复处理同一条消息的情况
			// 如果重复接受同一条消息，如果在readAck后就在map中删除，那在handleWrite之前还可以再次接收和处理同一个id
			// 的消息，这就造成了资源浪费
			if s.isAck(message) {
				conn.messageMu.Lock()
				delete(conn.readMessageSeq, message.Id)
				conn.messageMu.Unlock()
			}
		}
	}
}

func (s *Server) Stop() {
	s.Info("websocket server stop")
}
