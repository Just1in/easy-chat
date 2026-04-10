/*
$$$
对第三方库websocket连接进行包装
1.主要是加入心跳机制，模仿grpc的代码，通过计时器来判断空闲时间是否超过最大限制
2.读写操作在底层操作基础上还均会调整空闲状态的值
*/

package websocket

import (
	"github.com/gorilla/websocket"
	"net/http"
	"sync"
	"time"
)

type Conn struct {
	*websocket.Conn
	s   *Server
	Uid string // 保存连接的uid方便后续处理

	idle              time.Time
	maxConnectionIdle time.Duration

	done chan struct{}

	idleMu sync.Mutex

	// 实现ack机制
	messageMu      sync.Mutex
	readMessage    []*Message          // 保存客户端发送的消息
	readMessageSeq map[string]*Message // 保存客户端发送的最新消息

	message chan *Message
}

func NewConn(s *Server, w http.ResponseWriter, r *http.Request) *Conn {
	// 支持websocket子协议的操作
	var responseHeader http.Header
	if protocol := r.Header.Get("Sec-WebSocket-Protocol"); protocol != "" {
		responseHeader = http.Header{"Sec-WebSocket-Protocol": []string{protocol}}
	}

	c, err := s.upgrader.Upgrade(w, r, responseHeader)
	if err != nil {
		s.Errorf("upgrade err %v", err)
		return nil
	}

	conn := &Conn{
		Conn:              c,
		s:                 s,
		idle:              time.Now(),
		maxConnectionIdle: s.opt.maxConnectionIdle,
		done:              make(chan struct{}),
		readMessage:       make([]*Message, 0),
		readMessageSeq:    make(map[string]*Message),
		message:           make(chan *Message, 1), // 容量为1，这保证了数据的有序性
	}

	// 开启异步检测机制
	go conn.keepalive()
	return conn
}

func (c *Conn) ReadMessage() (messageType int, p []byte, err error) {
	messageType, p, err = c.Conn.ReadMessage()
	// 不能在读取之前加锁，因为这个是互斥锁，会导致无法读取并阻塞程序，只有第一次调用此函数时会进行c.Conn.ReadMessage()，之后都没有锁
	c.idleMu.Lock()
	defer c.idleMu.Unlock()

	// 调整为不空闲
	c.idle = time.Time{}
	return
}

func (c *Conn) WriteMessage(messageType int, data []byte) error {
	// 第三方库的WriteMessage线程不安全
	c.idleMu.Lock()
	defer c.idleMu.Unlock()

	err := c.Conn.WriteMessage(messageType, data)

	// 写完立马变为空闲状态
	c.idle = time.Now()
	return err
}

func (c *Conn) keepalive() {
	idleTimer := time.NewTimer(c.maxConnectionIdle)
	defer func() {
		idleTimer.Stop()
	}()

	for {
		select {
		case <-idleTimer.C:
			c.idleMu.Lock()
			idle := c.idle
			if idle.IsZero() { // The connection is non-idle.
				c.idleMu.Unlock()
				idleTimer.Reset(c.maxConnectionIdle)
				continue
			}
			val := c.maxConnectionIdle - time.Since(idle)
			c.idleMu.Unlock()
			if val <= 0 {
				c.s.Close(c)
				return
			}
			idleTimer.Reset(val)
		case <-c.done:
			return
		}
	}
}

func (c *Conn) appendMsgMq(msg *Message) {
	c.messageMu.Lock()
	defer c.messageMu.Unlock()

	// 检查队列已有此消息，有则对序号进行更新
	if m, ok := c.readMessageSeq[msg.Id]; ok {
		// 这可以处理重复发送一条消息的情况，在kafka处理之前接收到同一条消息，
		// 在哈希表能查到但是队列中没有，直接跳过可以防止重复处理
		if len(c.readMessage) == 0 {
			return
		}

		// 未进行确认，最新的ack不比旧的大
		if m.AckSeq >= msg.AckSeq {
			return
		}

		// 均没问题则更新序号
		c.readMessageSeq[msg.Id] = msg
		return
	}

	// 还没有进行ack确认，避免客户端重复发生ack
	if msg.FrameType == FrameAck {
		return
	}

	c.readMessage = append(c.readMessage, msg)
	c.readMessageSeq[msg.Id] = msg
}

func (c *Conn) Close() error {
	//这个逻辑是为了实现幂等的通道关闭操作，如果chan未关闭则关闭，如果chan已关闭则不会再次关闭（关闭已关闭的通道会导致panic）
	select {
	case <-c.done:
	default:
		// 关闭 c.done 通道，这会使所有监听 c.done 的 goroutine 收到一个值
		close(c.done)
	}

	return c.Conn.Close()
}
