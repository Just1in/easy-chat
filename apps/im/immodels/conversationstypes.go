package immodels

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// 用户会话记录，记录的是用户真实的会话情况，也就是有很多未读消息的情况
// 相对的，Conversation数据库保存的是真实的会话记录，会话有多少聊天就保存多少
type Conversations struct {
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`

	UserId           string                   `bson:"userId"`
	ConversationList map[string]*Conversation `bson:"conversationList"`

	UpdateAt time.Time `bson:"updateAt,omitempty" json:"updateAt,omitempty"`
	CreateAt time.Time `bson:"createAt,omitempty" json:"createAt,omitempty"`
}
