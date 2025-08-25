package ports

import "context"

type EventBus interface {
	Publish(ctx context.Context, topic string, event interface{}) error
	Subscribe(ctx context.Context, topic string, handler func(event interface{})) error
	Unsubscribe(ctx context.Context, topic string) error
}
