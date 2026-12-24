package events

import (
	"context"
	"log/slog"
	"sync"
)

type Event struct {
	Type   string
	UserID int64
	TaskID int64
	Title  string
}

type Bus struct {
	ch       chan Event
	wg       sync.WaitGroup
	consumer func(context.Context, Event)
	ctx      context.Context
	cancel   context.CancelFunc
	once     sync.Once
}

func NewBus(ctx context.Context, buf int, consumer func(context.Context, Event)) *Bus {
	c, cancel := context.WithCancel(ctx)
	b := &Bus{
		ch:       make(chan Event, buf),
		consumer: consumer,
		ctx:      c,
		cancel:   cancel,
	}
	b.wg.Go(func() {
		for {
			select {
			case <-b.ctx.Done():
				// 退出前尽量排空队列中已有的事件
				for {
					select {
					case e := <-b.ch:
						b.consumer(context.Background(), e)
					default:
						return
					}
				}
			case e := <-b.ch:
				b.consumer(b.ctx, e)
			}
		}
	})
	return b
}

func (b *Bus) Publish(e Event) {
	select {
	case b.ch <- e:
	default:
		slog.Warn("event dropped: queue full", "type", e.Type, "task_id", e.TaskID)
	}
}

// Close 停止接收新事件并等待消费者处理完队列中的剩余事件。
func (b *Bus) Close() {
	b.once.Do(func() {
		b.cancel()
		b.wg.Wait()
	})
}
