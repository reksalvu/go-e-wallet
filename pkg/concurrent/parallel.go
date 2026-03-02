package concurrent

import (
	"context"
	"sync"
)

// Result represents the outcome of a concurrent operation
type Result[T any] struct {
	Value T
	Err   error
}

// Parallel2 executes two functions concurrently and returns both results
func Parallel2[T1, T2 any](
	ctx context.Context,
	fn1 func(context.Context) (T1, error),
	fn2 func(context.Context) (T2, error),
) (Result[T1], Result[T2]) {
	result1 := Result[T1]{}
	result2 := Result[T2]{}
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		value, err := fn1(ctx)
		result1.Value = value
		result1.Err = err
	}()

	go func() {
		defer wg.Done()
		value, err := fn2(ctx)
		result2.Value = value
		result2.Err = err
	}()

	wg.Wait()
	return result1, result2
}

// WorkerPool represents a pool of concurrent workers
type WorkerPool[T any] struct {
	worker   func(context.Context, T) error
	workers  int
	jobsChan chan T
	wg       sync.WaitGroup
	ctx      context.Context
	cancel   context.CancelFunc
}

// NewWorkerPool creates a new worker pool with specified number of workers
func NewWorkerPool[T any](ctx context.Context, numWorkers int, worker func(context.Context, T) error) *WorkerPool[T] {
	workerCtx, cancel := context.WithCancel(ctx)
	pool := &WorkerPool[T]{
		worker:   worker,
		workers:  numWorkers,
		jobsChan: make(chan T, numWorkers*2),
		ctx:      workerCtx,
		cancel:   cancel,
	}

	pool.start()
	return pool
}

func (p *WorkerPool[T]) start() {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.workerLoop()
	}
}

func (p *WorkerPool[T]) workerLoop() {
	defer p.wg.Done()
	for {
		select {
		case <-p.ctx.Done():
			return
		case job, ok := <-p.jobsChan:
			if !ok {
				return
			}
			_ = p.worker(p.ctx, job)
		}
	}
}

// Submit adds a job to the worker pool
func (p *WorkerPool[T]) Submit(job T) error {
	select {
	case <-p.ctx.Done():
		return p.ctx.Err()
	case p.jobsChan <- job:
		return nil
	}
}

// Close waits for all workers to finish and closes the pool
func (p *WorkerPool[T]) Close() {
	close(p.jobsChan)
	p.wg.Wait()
	p.cancel()
}

// Stop immediately stops the worker pool
func (p *WorkerPool[T]) Stop() {
	p.cancel()
	close(p.jobsChan)
	p.wg.Wait()
}
