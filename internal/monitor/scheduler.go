package monitor

import (
	"context"
	"log"
	"sync"
	"time"

	"opsdoctor/internal/task"
	"opsdoctor/pkg/models"
)

type Scheduler struct {
	store    *Store
	taskMgr  *task.TaskManager
	mu       sync.Mutex
	timers   map[int64]*time.Timer
	ctx      context.Context
	cancel   context.CancelFunc
	onUpdate func()
}

func NewScheduler(store *Store, taskMgr *task.TaskManager, onUpdate func()) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	return &Scheduler{
		store:    store,
		taskMgr:  taskMgr,
		timers:   make(map[int64]*time.Timer),
		ctx:      ctx,
		cancel:   cancel,
		onUpdate: onUpdate,
	}
}

func (s *Scheduler) Start() {
	items, err := s.store.GetEnabledItems()
	if err != nil {
		log.Printf("Failed to load monitor items: %v", err)
		return
	}
	for _, item := range items {
		s.scheduleItem(item)
	}
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, timer := range s.timers {
		timer.Stop()
		delete(s.timers, id)
	}
	s.cancel()
}

func (s *Scheduler) Refresh() {
	s.mu.Lock()
	for id, timer := range s.timers {
		timer.Stop()
		delete(s.timers, id)
	}
	s.mu.Unlock()

	items, err := s.store.GetEnabledItems()
	if err != nil {
		return
	}
	for _, item := range items {
		s.scheduleItem(item)
	}
}

func (s *Scheduler) scheduleItem(item MonitorItem) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if old, ok := s.timers[item.ID]; ok {
		old.Stop()
	}

	interval := time.Duration(item.Interval) * time.Second
	if interval < 30*time.Second {
		interval = 30 * time.Second
	}

	s.runOnce(item)

	timer := time.AfterFunc(interval, func() {
		s.runOnce(item)
		s.rescheduleItem(item.ID, interval)
	})
	s.timers[item.ID] = timer
}

func (s *Scheduler) rescheduleItem(id int64, interval time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	timer := time.AfterFunc(interval, func() {
		items, err := s.store.GetItems()
		if err != nil {
			return
		}
		for _, item := range items {
			if item.ID == id && item.Enabled {
				s.runOnce(item)
				s.rescheduleItem(id, interval)
				return
			}
		}
	})
	s.timers[id] = timer
}

func (s *Scheduler) runOnce(item MonitorItem) {
	for _, toolName := range item.Tools {
		input := models.Input{
			"target":       item.Host,
			"duration":     5,
			"final_status": "Success",
		}
		if toolName == "Ping Doctor" {
			input["count"] = 4
		}
		if toolName == "DNS Checker" {
			input["record_type"] = "A"
		}

		taskID, err := s.taskMgr.Submit(toolName, item.Host, input)
		if err != nil {
			continue
		}

		go s.watchTask(item.ID, taskID, toolName)
	}
}

func (s *Scheduler) watchTask(monitorID int64, taskID string, toolType string) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	timeout := time.After(120 * time.Second)
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-timeout:
			return
		case <-ticker.C:
			task, ok := s.taskMgr.GetTask(taskID)
			if !ok {
				return
			}
			if task.Status == models.StatusSuccess ||
				task.Status == models.StatusWarning ||
				task.Status == models.StatusFailed ||
				task.Status == models.StatusCancelled ||
				task.Status == models.StatusTimeout {

				score := 0
				summary := ""
				if task.Result != nil {
					score = task.Result.HealthScore
					summary = task.Result.Summary
				}
				s.store.SaveResult(monitorID, toolType, taskID, string(task.Status), score, summary)
				if s.onUpdate != nil {
					s.onUpdate()
				}
				return
			}
		}
	}
}
