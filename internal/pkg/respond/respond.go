// Package respond holds the wrappers that generated HTTP handlers respond with.
// buf.gen.yaml names them for protoc-gen-sphere.
//
// They clear the fields marked sensitive in the sphere.protent options, at any
// depth, so a service that forgets Redact does not leak a password. To return
// such a value on purpose, put it in a field of the response message itself.
//
// The generated api packages import this one, so it must not import them.
package respond

import (
	"github.com/go-sphere/httpx"
	"github.com/go-sphere/protent"
	"github.com/go-sphere/sphere/server/httpz"
	"google.golang.org/protobuf/proto"
)

// WithJson is httpz.WithJson for a response without sensitive fields. The
// message the handler returns is not changed.
func WithJson[T any](handler func(ctx httpx.Context) (T, error)) httpx.Handler {
	return httpz.WithJson(func(ctx httpx.Context) (T, error) {
		v, err := handler(ctx)
		if err != nil {
			return v, err
		}
		return redact(v), nil
	})
}

// WithSSE is httpz.WithSSE for events without sensitive fields.
func WithSSE[T any](prepare func(ctx httpx.Context) (httpz.SSEStream[T], error)) httpx.Handler {
	return httpz.WithSSE(func(ctx httpx.Context) (httpz.SSEStream[T], error) {
		stream, err := prepare(ctx)
		if err != nil || stream == nil {
			return nil, err
		}
		return func(send func(T) error) error {
			return stream(func(v T) error { return send(redact(v)) })
		}, nil
	})
}

func redact[T any](v T) T {
	if m, ok := any(v).(proto.Message); ok {
		return protent.RedactDeep(m).(T)
	}
	return v
}
