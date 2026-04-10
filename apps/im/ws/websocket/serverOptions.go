package websocket

import "time"

type ServerOptions func(opt *serverOption)

type serverOption struct {
	Authenticaition
	pattern           string
	maxConnectionIdle time.Duration

	ack        AckType
	ackTimeout time.Duration

	concurrency int // websocket并发量级
}

// 在NewServer中使用
func newServerOption(opts ...ServerOptions) *serverOption {
	// 默认对象
	o := &serverOption{
		Authenticaition:   new(authenticaition),
		maxConnectionIdle: defaultMaxConnectionIdle,
		pattern:           "/ws",
		ackTimeout:        defaultAckTimeout,
		concurrency:       defaultConcurrency,
	}

	for _, opt := range opts {
		opt(o)
	}
	return o
}

func WithServerAuthenticaition(auth Authenticaition) ServerOptions {
	return func(opt *serverOption) {
		opt.Authenticaition = auth
	}
}

func WithServerACK(ack AckType) ServerOptions {
	return func(opt *serverOption) {
		opt.ack = ack
	}
}

func WithServerPattern(pattern string) ServerOptions {
	return func(opt *serverOption) {
		opt.pattern = pattern
	}
}

func WithServerMaxConnectionIdle(maxConnectionIdle time.Duration) ServerOptions {
	return func(opt *serverOption) {
		if maxConnectionIdle > 0 {
			opt.maxConnectionIdle = maxConnectionIdle
		}
	}
}
