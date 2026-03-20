package schedules

import (
	"github.com/fulukon/go-work/app/configs"
	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	Cron string
}

func NewScheduler(cron string) *Scheduler {
	return &Scheduler{
		Cron: configs.Cron,
	}
}

func (s *Scheduler) Validate() error {
	// cron式のチェック
	_, err := cron.ParseStandard(s.Cron)
	if err != nil {
		return err
	}
	return nil
}
