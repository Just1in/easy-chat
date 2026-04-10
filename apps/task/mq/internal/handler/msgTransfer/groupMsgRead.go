/*
1.合并发送是普通未读消息处理的优化方法，优化的地方是某个用户已读某条消息后不再直接向其他所有用户通知了，而是多个消息合并为一个大消息再发送，保存数据库其实和优化前没区别
2.用于合并一个conversation的多次已读消息，一个push可以包含会话内的多条聊天消息
3.在合并完之后其实就弃用了，msgReadTransfer的groupMsgs再遇见该会话会创建新建groupMsgRead
*/

package msgTransfer

import (
	"easy-chat/apps/im/ws/ws"
	"easy-chat/pkg/constants"
	"github.com/zeromicro/go-zero/core/logx"
	"sync"
	"time"
)

type groupMsgRead struct {
	mu             sync.Mutex
	conversationId string
	push           *ws.Push
	pushCh         chan *ws.Push // pushCh其实就是MsgReadTransfer的push，因为他被赋值MsgReadTransfer的push，这是引用类型
	count          int
	// 上次推送时间
	pushTime time.Time
	done     chan struct{}
}

func newGroupMsgRead(push *ws.Push, pushCh chan *ws.Push) *groupMsgRead {
	m := &groupMsgRead{
		conversationId: push.ConversationId,
		push:           push,
		pushCh:         pushCh,
		count:          1,
		pushTime:       time.Now(),
		done:           make(chan struct{}),
	}
	go m.transfer()
	return m
}

func (m *groupMsgRead) mergePush(push *ws.Push) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.count++
	// 合并该push的已读列表
	for id, read := range push.ReadRecords {
		m.push.ReadRecords[id] = read
	}
}

// 对于合并消息的限制条件进行异步检查
func (m *groupMsgRead) transfer() {
	// 这里的timer是一个定期检查时间，并非最大发送时间
	timer := time.NewTimer(GroupMsgReadRecordDelayTime / 2)
	defer timer.Stop()

	for {
		select {
		case <-m.done:
			return
		case <-timer.C: // 定期检查
			m.mu.Lock()

			pushTime := m.pushTime
			push := m.push
			val := GroupMsgReadRecordDelayTime - time.Since(pushTime)
			// 如果未超时且数量没超且push为空，则跳过，其中push只要为空其实就不可能发送，所以是||
			if val > 0 && m.count < GroupMsgReadRecordDelayCount || push == nil {
				// 重置定时器,重置为最大剩余时间
				if val > 0 {
					timer.Reset(val)
				}
				m.mu.Unlock()
				continue
			}

			// 如果上边判断为false，那肯定是超时了或数量超了，且push绝对不是空。因此现在要发送了
			// 先重置整个groupMsg
			m.pushTime = time.Now()
			m.push = nil
			m.count = 0
			// 这里重置定时器是为了下次进入default分支清理空闲状态
			timer.Reset(GroupMsgReadRecordDelayTime / 2)
			m.mu.Unlock()
			// 发送push
			logx.Infof("超出了合并的时间或数量要求，进行合并消息的推送，push is %v", push)
			m.pushCh <- push
		default: // 默认出口，其实就是不定期检查的时候做的事，对最大个数和空闲状态进行检查
			m.mu.Lock()
			// 定期检查之外只需要检查个数即可
			if m.count >= GroupMsgReadRecordDelayCount {
				push := m.push
				m.pushTime = time.Now()
				m.push = nil
				m.count = 0
				m.mu.Unlock()
				// 发送push
				logx.Infof("default分支，超出了合并的数量要求，进行合并消息的推送，push is %v", push)
				m.pushCh <- push
				continue
			}

			// 判断是否是刚发送后的空闲状态，对这种状态要进行清理
			if m.isIdle() {
				m.mu.Unlock()
				// 使用MsgReadTransfer.transfer进行清理，这样流程比较通顺
				m.pushCh <- &ws.Push{
					ConversationId: m.conversationId,
					ChatType:       constants.GroupChatType,
				}
			} else {
				m.mu.Unlock()
				// 非空闲状态表示正在执行合并中，休眠for循环一段时间
				tempDelay := GroupMsgReadRecordDelayTime / 4
				if tempDelay > time.Second {
					tempDelay = time.Second
				}
				time.Sleep(tempDelay)
			}
		}
	}
}

// 空闲状态指的是合并消息发送后的状态，也就是死消息，不再使用的消息了，应该被删除了
func (m *groupMsgRead) IsIdle() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.IsIdle()
}

func (m *groupMsgRead) isIdle() bool {
	pushTime := m.pushTime
	val := GroupMsgReadRecordDelayTime*2 - time.Since(pushTime)
	if val <= 0 && m.push == nil && m.count == 0 {
		return true
	}
	return false
}

func (m *groupMsgRead) clear() {
	// 安全地、幂等地关闭一个channel，如果done未关闭则进入default关闭，如果已关闭则进入<-m.done分支什么也不做
	select {
	case <-m.done:
	default:
		close(m.done)
	}

	m.push = nil
}
