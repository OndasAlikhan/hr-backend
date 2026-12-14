package cron

import (
	"context"
	"log"
	"time"

	"hr-backend/internal/domain"
)

type UseCase interface {
	SyncVacancies(ctx context.Context) (domain.SyncResult, error)
}

// Scheduler runs the vacancies sync job on a fixed interval using a ticker.
type Scheduler struct {
	uc       UseCase
	interval time.Duration
	cancel   context.CancelFunc
	done     chan struct{}
}

func New(uc UseCase, interval time.Duration) *Scheduler {
	return &Scheduler{uc: uc, interval: interval, done: make(chan struct{})}
}

func (s *Scheduler) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	go s.loop(ctx)
}

func (s *Scheduler) loop(ctx context.Context) {
	defer close(s.done)
	s.runOnce(ctx)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.runOnce(ctx)
		}
	}
}

func (s *Scheduler) runOnce(ctx context.Context) {
	runCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	res, err := s.uc.SyncVacancies(runCtx)
	if err != nil {
		log.Printf("vacancy sync failed: %v", err)
		return
	}
	log.Printf("vacancy sync: fetched=%d created=%d updated=%d unchanged=%d archived=%d",
		res.Fetched, res.Created, res.Updated, res.Unchanged, res.Archived)
}

func (s *Scheduler) Stop() {
	if s.cancel != nil {
		s.cancel()
		<-s.done
	}
}
