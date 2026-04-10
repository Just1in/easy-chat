/**
websocket使用的通信格式，是websocket服务器可以接收和处理的格式，而且可用于与用户通信。不是具体聊天的格式
*/

package websocket

import "time"

type FrameType uint8

const (
	FrameData  FrameType = 0x0
	FramePing  FrameType = 0x1
	FrameAck   FrameType = 0x2
	FrameNoAck FrameType = 0x3
	FrameErr   FrameType = 0x9 //错误类型，供前端使用

	//FrameHeaders      FrameType = 0x1
	//FramePriority     FrameType = 0x2
	//FrameRSTStream    FrameType = 0x3
	//FrameSettings     FrameType = 0x4
	//FramePushPromise  FrameType = 0x5
	//FrameGoAway       FrameType = 0x7
	//FrameWindowUpdate FrameType = 0x8
	//FrameContinuation FrameType = 0x9
)

type Message struct {
	Id        string `json:"id"`
	FrameType `json:"frameType"`
	AckSeq    int         `json:"ackSeq"`
	ackTime   time.Time   `json:"ackTimeout"`
	errCount  int         `json:"errCount"`
	Method    string      `json:"method"`
	FromId    string      `json:"fromId"` // 消息来源，在服务器向客户端发送信息时使用
	Data      interface{} `json:"data"`
}

func NewMessage(fromId string, data interface{}) *Message {
	return &Message{
		FrameType: FrameData,
		FromId:    fromId,
		Data:      data,
	}
}

func NewErrMessage(err error) *Message {
	return &Message{
		FrameType: FrameErr,
		Data:      err.Error(),
	}
}
