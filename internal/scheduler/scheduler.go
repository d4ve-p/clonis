package scheduler

import (
	"context"
	"log"
	"sync"

	"github.com/d4ve-p/clonis/internal/backup"
	"github.com/d4ve-p/clonis/internal/database"
	"github.com/robfig/cron/v3"
)

type Service struct {
	Cron    *cron.Cron
	Store   *database.Store
	Engine  *backup.Engine
	mu      sync.Mutex
	entryID cron.EntryID
	ctx     context.Context
	cancel  context.CancelFunc
}

func New(store *database.Store, engine *backup.Engine) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	return &Service{
		Cron:   cron.New(),
		Store:  store,
		Engine: engine,
		ctx:    ctx,
		cancel: cancel,
	}
}

func (s *Service) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scheduleJobLocked()
	s.Cron.Start()
}

func (s *Service) Restart() {
	s.mu.Lock()
	defer s.mu.Unlock()
	log.Println("♻️  Scheduler Restarting with new settings...")
	s.scheduleJobLocked()
}

func (s *Service) Stop() {
	s.mu.Lock()
	s.cancel()
	stopCtx := s.Cron.Stop()
	s.mu.Unlock()
	<-stopCtx.Done()
}