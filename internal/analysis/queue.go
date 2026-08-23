package analysis

import (
	"context"
	"sync"

	"example.com/acoustic-observation-hub/internal/domain"
)

type Job struct {
	Recording domain.Recording
	Result    chan<- Candidate
}

type Queue struct {
	jobs    chan Job
	stop    chan struct{}
	once    sync.Once
	workers sync.WaitGroup
}

func NewQueue(buffer, workers int) *Queue {
	queue := &Queue{jobs: make(chan Job, buffer), stop: make(chan struct{})}
	for index := 0; index < workers; index++ {
		queue.workers.Add(1)
		go queue.work()
	}
	return queue
}

func (q *Queue) work() {
	defer q.workers.Done()
	for {
		select {
		case job := <-q.jobs:
			job.Result <- Score(job.Recording)
		case <-q.stop:
			return
		}
	}
}

func (q *Queue) Process(ctx context.Context, recordings []domain.Recording) ([]Candidate, error) {
	results := make(chan Candidate, len(recordings))
	for _, recording := range recordings {
		select {
		case q.jobs <- Job{Recording: recording, Result: results}:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	candidates := make([]Candidate, 0, len(recordings))
	for range recordings {
		select {
		case candidate := <-results:
			candidates = append(candidates, candidate)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return candidates, nil
}

func (q *Queue) Close() { q.once.Do(func() { close(q.stop); q.workers.Wait() }) }

func (q *Queue) Stopped() bool {
	select {
	case <-q.stop:
		return true
	default:
		return false
	}
}
