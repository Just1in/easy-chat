package websocket

import (
	"encoding/json"
	"github.com/gorilla/websocket"
	"net/url"
	"sync" // 引入 sync 包
)

type Client interface {
	Close() error
	Send(v any) error
	Read(v any) error
}

type client struct {
	sync.Mutex // 继承互斥锁，保护并发写入
	host       string
	*websocket.Conn
	opt dialOption
}

func NewClient(host string, opts ...DialOptions) *client {
	option := newDialOption(opts...)
	c := client{
		host: host,
		opt:  option,
	}
	conn, err := c.dail()
	if err != nil {
		// 允许初始连接失败，后续发送时重连
		// fmt.Printf("【警告】WebSocket 初始连接失败: %v\n", err)
	} else {
		c.Conn = conn
	}
	return &c
}

// 连接websockt服务器
func (c *client) dail() (*websocket.Conn, error) {
	u := url.URL{Scheme: "ws", Host: c.host, Path: c.opt.pattern}
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), c.opt.header)
	return conn, err
}

// 序列化为json格式，然后发送消息到websocket服务器
func (c *client) Send(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}

	// 加锁，防止 Kafka 并发消费时多个 goroutine 同时写一个 socket
	c.Lock()
	defer c.Unlock()

	// 防御性编程：如果连接为空（比如初始化失败或已断开）尝试重连
	if c.Conn == nil {
		conn, err := c.dail()
		if err != nil {
			return err
		}
		c.Conn = conn
	}

	err = c.WriteMessage(websocket.TextMessage, data)
	// 如果发送失败则重新建立连接重新发送一次
	if err != nil {
		conn, err := c.dail()
		if err != nil {
			return err
		}
		c.Conn = conn
		return c.WriteMessage(websocket.TextMessage, data)
	}
	return nil
}

// 读取服务器的消息 (如果也是并发读取，同样需要加锁)
func (c *client) Read(v any) error {
	// 如果业务场景下也会有并发读取的情况，最好也配一把读锁或共用一把锁
	if c.Conn == nil {
		return nil
	}
	_, msg, err := c.Conn.ReadMessage()
	if err != nil {
		return err
	}
	return json.Unmarshal(msg, v)
}
