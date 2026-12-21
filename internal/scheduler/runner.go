package scheduler

import (
	"log"
)

func (s *Service) scheduleJobLocked() {
	settings, err := s.Store.GetSettings()
	if err != nil {
		log.Printf("Scheduler Error: Could not load settings: %v", err)
		return
	}

	interval := settings["backup_interval"]
	if interval == "" {
		interval = "0 3 * * *"
	}

	jobCtx := s.ctx
	id, err := s.Cron.AddFunc(interval, func() {
		log.Println("⏰ Cron Triggered: Starting Backup...")
		if err := s.Engine.RunNow(jobCtx); err != nil {
			log.Printf("⏰ Cron Job Failed: %v", err)
		}
	})

	if err != nil {
		log.Printf("CRITICAL: Invalid cron schedule '%s': %v", interval, err)
		return
	}

	if s.entryID != 0 {
		s.Cron.Remove(s.entryID)
	}
	s.entryID = id
}