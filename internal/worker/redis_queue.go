package worker

import (
	"context"
	"encoding/json"
	"log"

	"github.com/hibiken/asynq"
)

type RedisQueue struct {
	client   *asynq.Client
	server   *asynq.Server
	mux      *asynq.ServeMux
	handlers map[string]Handler
}

type RedisConfig struct {
	Addr     string // e.g. "localhost:6379"
	Password string
	DB       int
	// asynq options
	Concurrency int
}

func NewRedisQueue(cfg RedisConfig) *RedisQueue {
	redisOpt := asynq.RedisClientOpt{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	}

	client := asynq.NewClient(redisOpt)
	server := asynq.NewServer(redisOpt, asynq.Config{
		Concurrency: cfg.Concurrency,
		Queues: map[string]int{
			"critical": 6, // higher priority
			"default":  3,
			"low":      1,
		},
	})

	return &RedisQueue{
		client:   client,
		server:   server,
		mux:      asynq.NewServeMux(),
		handlers: make(map[string]Handler),
	}
}

func (q *RedisQueue) Register(jobType string, h Handler) {
	q.handlers[jobType] = h
	// wrap Handler into asynq.HandlerFunc
	q.mux.HandleFunc(jobType, func(ctx context.Context, t *asynq.Task) error {
		// decode payload back into a raw job map
		raw := map[string]interface{}{}
		if err := json.Unmarshal(t.Payload(), &raw); err != nil {
			return err
		}
		job := &rawJob{jobType: t.Type(), payload: t.Payload()}
		return h(ctx, job)
	})
}

func (q *RedisQueue) Push(_ context.Context, job Job) error {
	payload, err := job.Payload()
	if err != nil {
		return err
	}
	task := asynq.NewTask(job.Type(), payload)
	_, err = q.client.Enqueue(task)
	return err
}

// Push with options (retry, delay, priority queue)
func (q *RedisQueue) PushOpts(job Job, opts ...asynq.Option) error {
	payload, err := job.Payload()
	if err != nil {
		return err
	}
	task := asynq.NewTask(job.Type(), payload)
	_, err = q.client.Enqueue(task, opts...)
	return err
}

func (q *RedisQueue) Start(_ context.Context) error {
	return q.server.Start(q.mux)
}

func (q *RedisQueue) Shutdown() {
	q.server.Shutdown()
	q.client.Close()
	log.Println("🛑 RedisQueue shutting down")
}

// internal helper — wraps raw asynq task payload as a Job
type rawJob struct {
	jobType string
	payload []byte
}

func (r *rawJob) Type() string             { return r.jobType }
func (r *rawJob) Payload() ([]byte, error) { return r.payload, nil }
