package checker

import "errors"

var (
	ErrWorkerPoolStarted    = errors.New("worker pool already started")
	ErrWorkerPoolNotStarted = errors.New("worker pool not started")
)
