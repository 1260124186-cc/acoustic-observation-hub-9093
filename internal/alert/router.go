package alert

import (
	"fmt"
	"sync"
	"time"

	"example.com/acoustic-observation-hub/internal/domain"
)

type Router struct {
	mu      sync.Mutex
	notices []domain.AlertNotice
	now     func() time.Time
	next    int
}

func NewRouter() *Router { return &Router{now: time.Now} }

func (r *Router) Publish(observationID string, signals []domain.SpeciesSignal) []domain.AlertNotice {
	r.mu.Lock()
	defer r.mu.Unlock()
	created := make([]domain.AlertNotice, 0)
	for _, signal := range signals {
		if !signal.Rare {
			continue
		}
		// Deduplication is scoped per observation: a prior
		// independent observation's alert must not suppress a
		// new alert for the same rare signal in this observation.
		duplicate := false
		for _, existing := range r.notices {
			if existing.ObservationID == observationID && existing.Signal.Label == signal.Label {
				duplicate = true
			}
		}
		if duplicate {
			continue
		}
		r.next++
		notice := domain.AlertNotice{ID: fmt.Sprintf("alert-%06d", r.next), ObservationID: observationID, Signal: signal, CreatedAt: r.now().UTC()}
		r.notices = append(r.notices, notice)
		created = append(created, notice)
	}
	return created
}

func (r *Router) List(observationID string) []domain.AlertNotice {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]domain.AlertNotice, 0)
	for _, notice := range r.notices {
		if notice.ObservationID == observationID {
			out = append(out, notice)
		}
	}
	return out
}
func (r *Router) Count() int { r.mu.Lock(); defer r.mu.Unlock(); return len(r.notices) }
