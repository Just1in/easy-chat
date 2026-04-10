package websocket

import "net/http"

type DialOptions func(option *dialOption)

type dialOption struct {
	pattern string
	header  http.Header
}

func newDialOption(opts ...DialOptions) dialOption {
	o := dialOption{
		pattern: "/ws",
		header:  nil,
	}

	for _, opt := range opts {
		opt(&o)
	}
	return o
}

func WithClientPattern(pattern string) DialOptions {
	return func(o *dialOption) {
		o.pattern = pattern
	}
}

func WithClientHeader(header http.Header) DialOptions {
	return func(o *dialOption) {
		o.header = header
	}
}
