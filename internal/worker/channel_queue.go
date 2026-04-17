package worker

import (
    "context"
    "log"
)

type Handler func(ctx context.Context, job Job) error

type ChannelQueue struct {
    queue      chan Job
    handlers   map[string]Handler
    numWorkers int
}

func NewChannelQueue(bufferSize, numWorkers int) *ChannelQueue {
    return &ChannelQueue{
        queue:      make(chan Job, bufferSize),
        handlers:   make(map[string]Handler),
        numWorkers: numWorkers,
    }
}

func (q *ChannelQueue) Register(jobType string, h Handler) {
    q.handlers[jobType] = h
}

func (q *ChannelQueue) Push(_ context.Context, job Job) error {
    select {
    case q.queue <- job:
    default:
        log.Printf("⚠️ Channel queue full, dropping: %s", job.Type())
    }
    return nil
}

func (q *ChannelQueue) Start(ctx context.Context) error {
    for i := 0; i < q.numWorkers; i++ {
        go func() {
            for {
                select {
                case job := <-q.queue:
                    h, ok := q.handlers[job.Type()]
                    if !ok {
                        log.Printf("❌ No handler: %s", job.Type())
                        continue
                    }
                    if err := h(ctx, job); err != nil {
                        log.Printf("❌ Job [%s] failed: %v", job.Type(), err)
                    }
                case <-ctx.Done():
                    return
                }
            }
        }()
    }
    return nil
}

func (q *ChannelQueue) Shutdown() {
    log.Println("🛑 ChannelQueue shutting down")
}