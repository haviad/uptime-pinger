package checker

import (
	"context"
	"sync"
)

// Waiter blocks until the caller may start one more check.
// *ratelimit.Bucket implements it.
type Waiter interface {
	Wait(ctx context.Context) error
}

// Pool runs checks on a fixed number of goroutines.
// Jobs go in through Submit. Results come out of Results.
type Pool struct {
	check   Checker
	limit   Waiter // may be nil
	workers int
	jobs    chan Job
	results chan Result
}

// NewPool returns a pool. Call Start before Submit.
func NewPool(c Checker, workers int, limit Waiter) *Pool {
	return &Pool{
		check:   c,
		limit:   limit,
		workers: workers,
		jobs:    make(chan Job, workers*4),
		results: make(chan Result, workers*4),
	}
}

// Results is closed after ctx ends and every worker has stopped.
func (p *Pool) Results() <-chan Result { return p.results }

// Start launches the workers. They stop when ctx ends.
func (p *Pool) Start(ctx context.Context) {
	var wg sync.WaitGroup
	wg.Add(p.workers)
	for i := 0; i < p.workers; i++ {
		go func() {
			defer wg.Done()
			p.work(ctx)
		}()
	}
	go func() {
		wg.Wait()
		close(p.results)
	}()
}

func (p *Pool) work(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case j := <-p.jobs:
			if p.limit != nil && p.limit.Wait(ctx) != nil {
				return
			}
			r := p.check.Check(ctx, j)
			select {
			case p.results <- r:
			case <-ctx.Done():
				return
			}
		}
	}
}

// Submit queues a job. It blocks while the queue is full.
func (p *Pool) Submit(ctx context.Context, j Job) error {
	select {
	case p.jobs <- j:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// TrySubmit queues a job if there is room. It never blocks.
func (p *Pool) TrySubmit(j Job) bool {
	select {
	case p.jobs <- j:
		return true
	default:
		return false
	}
}

// CheckAll checks every job with a pool of workers and returns all results.
// The order of results is not the order of jobs. If ctx ends early, the
// slice holds the results finished so far.
func CheckAll(ctx context.Context, c Checker, jobs []Job, workers int, limit Waiter) []Result {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	p := NewPool(c, workers, limit)
	p.Start(ctx)

	go func() {
		for _, j := range jobs {
			if p.Submit(ctx, j) != nil {
				return
			}
		}
	}()

	out := make([]Result, 0, len(jobs))
	for r := range p.Results() {
		out = append(out, r)
		if len(out) == len(jobs) {
			cancel()
		}
	}
	return out
}
