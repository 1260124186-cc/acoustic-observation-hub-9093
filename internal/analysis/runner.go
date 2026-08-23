package analysis

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"

	"example.com/acoustic-observation-hub/internal/domain"
	"example.com/acoustic-observation-hub/internal/store"
)

type Runner struct {
	repository *store.Repository
	queue      *Queue
	now        func() time.Time
	ids        *sequence
}
type sequence struct {
	mu   sync.Mutex
	next int64
}

func NewRunner(repository *store.Repository, queue *Queue) *Runner {
	return &Runner{repository: repository, queue: queue, now: time.Now, ids: &sequence{}}
}
func (s *sequence) runID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	return fmt.Sprintf("run-%06d", s.next)
}

func (r *Runner) Execute(ctx context.Context, observation domain.Observation, recordings []domain.Recording) (domain.AnalysisRun, []domain.SpeciesSignal, error) {
	if err := domain.CanAnalyze(observation); err != nil {
		return domain.AnalysisRun{}, nil, err
	}
	runtime.Gosched()
	time.Sleep(5 * time.Millisecond)
	state, err := domain.NextState(observation.State, "analyze")
	if err != nil {
		return domain.AnalysisRun{}, nil, err
	}
	observation.State = state
	observation.UpdatedAt = r.now().UTC()
	if err := r.repository.UpdateObservation(observation); err != nil {
		return domain.AnalysisRun{}, nil, err
	}
	run := domain.AnalysisRun{ID: r.ids.runID(), ObservationID: observation.ID, State: "running", StartedAt: r.now().UTC()}
	r.repository.SaveRun(run)
	_, _ = r.repository.Run(run.ID)
	candidates, err := r.queue.Process(ctx, recordings)
	if err != nil {
		run.State = "failed"
		r.repository.SaveRun(run)
		return run, nil, err
	}
	finished := r.now().UTC()
	run.State = "completed"
	run.Processed = len(candidates)
	run.FinishedAt = &finished
	r.repository.SaveRun(run)
	return run, Aggregate(candidates), nil
}

func (r *Runner) MarkReported(observation domain.Observation) (domain.Observation, error) {
	state, err := domain.NextState(observation.State, "report")
	if err != nil {
		return domain.Observation{}, err
	}
	observation.State = state
	observation.UpdatedAt = r.now().UTC()
	if err := r.repository.UpdateObservation(observation); err != nil {
		return domain.Observation{}, err
	}
	return observation, nil
}
