package cron

import (
	"context"
	"log"

	"github.com/robfig/cron/v3"
)

type UseCase interface {
	CountStaleUsers(ctx context.Context) (int, error)
}

type Cron struct {
	c  *cron.Cron
	uc UseCase
}

func New(uc UseCase) *Cron {
	return &Cron{c: cron.New(), uc: uc}
}

func (cr *Cron) Start(spec string) error {
	if _, err := cr.c.AddFunc(spec, cr.staleUsersJob); err != nil {
		return err
	}
	cr.c.Start()
	return nil
}

func (cr *Cron) Stop() {
	cr.c.Stop()
}

func (cr *Cron) staleUsersJob() {
	n, err := cr.uc.CountStaleUsers(context.Background())
	if err != nil {
		log.Printf("cron: stale users job failed: %v", err)
		return
	}
	log.Printf("cron: stale users count = %d", n)
}
