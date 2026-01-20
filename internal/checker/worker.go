package checker

import (
	"context"
	"sync"
	"sync/atomic"
)

// WorkerPoolImpl implements the WorkerPool interface
type WorkerPoolImpl struct {
	workerCount int
	jobs        chan Job
	results     chan Result
	checker     URLChecker
	rateLimiter RateLimiter
	wg          sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
	started     int32
	jobsDone    int32
	totalJobs   int32
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(workerCount int, checker URLChecker, rateLimiter RateLimiter) *WorkerPoolImpl {
	return &WorkerPoolImpl{
		workerCount: workerCount,
		jobs:        make(chan Job, workerCount*2), // Buffer for better performance
		results:     make(chan Result, workerCount*2),
		checker:     checker,
		rateLimiter: rateLimiter,
	}
}

// Start initializes and starts the worker goroutines
func (wp *WorkerPoolImpl) Start(ctx context.Context) error {
	if !atomic.CompareAndSwapInt32(&wp.started, 0, 1) {
		return ErrWorkerPoolStarted
	}

	wp.ctx, wp.cancel = context.WithCancel(ctx)

	// Start worker goroutines
	for i := 0; i < wp.workerCount; i++ {
		wp.wg.Add(1)
		go wp.worker(i)
	}

	// Start a goroutine to close results channel when all jobs are done
	go func() {
		wp.wg.Wait()
		close(wp.results)
	}()

	return nil
}

// Submit adds a job to the queue
func (wp *WorkerPoolImpl) Submit(job Job) error {
	if atomic.LoadInt32(&wp.started) == 0 {
		return ErrWorkerPoolNotStarted
	}

	atomic.AddInt32(&wp.totalJobs, 1)

	select {
	case wp.jobs <- job:
		return nil
	case <-wp.ctx.Done():
		return wp.ctx.Err()
	}
}

// Results returns the read-only results channel
func (wp *WorkerPoolImpl) Results() <-chan Result {
	return wp.results
}

// Close gracefully shuts down the worker pool
func (wp *WorkerPoolImpl) Close() error {
	if atomic.LoadInt32(&wp.started) == 0 {
		return nil
	}

	// Cancel context to signal workers to stop
	wp.cancel()

	// Close jobs channel
	close(wp.jobs)

	// Don't wait here - let the results channel goroutine handle it
	atomic.StoreInt32(&wp.started, 0)

	return nil
}

// worker is the main worker function
func (wp *WorkerPoolImpl) worker(id int) {
	defer wp.wg.Done()

	for {
		select {
		case job, ok := <-wp.jobs:
			if !ok {
				// Jobs channel closed, worker should exit
				return
			}

			// Apply rate limiting if configured
			if wp.rateLimiter != nil {
				if err := wp.rateLimiter.Wait(wp.ctx); err != nil {
					// Context was cancelled
					return
				}
			}

			// Check the URL
			result := wp.checker.Check(wp.ctx, job)

			atomic.AddInt32(&wp.jobsDone, 1)

			// Send result
			select {
			case wp.results <- result:
				// Continue to next job
			case <-wp.ctx.Done():
				return
			}

		case <-wp.ctx.Done():
			// Context cancelled
			return
		}
	}
}
