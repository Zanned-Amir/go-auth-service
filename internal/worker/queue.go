package worker

import "context"

type Queue interface {
	Push(ctx context.Context, job Job) error
	Start(ctx context.Context) error
	Shutdown()
	Register(jobType string, h Handler)
}
