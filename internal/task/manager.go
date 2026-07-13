package task

import (
	"context"
	"fmt"
	"sync"
	"time"

	"opsdoctor/internal/tools"
	"opsdoctor/pkg/models"

	"github.com/google/uuid"
)

type TaskManager struct {
	mu           sync.RWMutex
	tasks        map[string]*models.Task
	taskQueue    chan *models.Task
	workersCount int
	tools        map[string]tools.Tool
	eventsChan   chan models.Event
	onTaskUpdate func(*models.Task)
	onEvent      func(models.Event)
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup
}

func NewTaskManager(workersCount int, ctx context.Context) *TaskManager {
	appCtx, cancel := context.WithCancel(ctx)
	mgr := &TaskManager{
		tasks:        make(map[string]*models.Task),
		taskQueue:    make(chan *models.Task, 100),
		workersCount: workersCount,
		tools:        make(map[string]tools.Tool),
		eventsChan:   make(chan models.Event, 500),
		ctx:          appCtx,
		cancel:       cancel,
	}

	return mgr
}

func (tm *TaskManager) RegisterTool(name string, t tools.Tool) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.tools[name] = t
}

func (tm *TaskManager) RegisterCallbacks(onTaskUpdate func(*models.Task), onEvent func(models.Event)) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.onTaskUpdate = onTaskUpdate
	tm.onEvent = onEvent
}

func (tm *TaskManager) Start() {
	tm.wg.Add(tm.workersCount)
	for i := 0; i < tm.workersCount; i++ {
		go tm.worker(i)
	}
	go tm.eventListener()
}

func (tm *TaskManager) Stop() {
	tm.cancel()
	close(tm.taskQueue)
	tm.wg.Wait()
	close(tm.eventsChan)
}

func (tm *TaskManager) Submit(toolType string, target string, input models.Input) (string, error) {
	tm.mu.Lock()
	tool, exists := tm.tools[toolType]
	tm.mu.Unlock()

	if !exists {
		return "", fmt.Errorf("tool type %s is not registered", toolType)
	}

	if err := tool.Validate(input); err != nil {
		return "", fmt.Errorf("invalid input for tool %s: %w", toolType, err)
	}

	taskID := uuid.New().String()
	if input == nil {
		input = make(models.Input)
	}
	input["task_id"] = taskID

	task := &models.Task{
		ID:            taskID,
		Type:          toolType,
		Target:        target,
		Status:        models.StatusQueued,
		StartTime:     time.Now(),
		Progress:      0.0,
		Input:         input,
		ResultSummary: "Waiting in queue...",
	}

	tm.mu.Lock()
	tm.tasks[taskID] = task
	tm.mu.Unlock()

	tm.triggerTaskUpdate(task)

	select {
	case tm.taskQueue <- task:
		return taskID, nil
	default:
		// Queue full, fail the task immediately
		task.Status = models.StatusFailed
		task.ResultSummary = "Task queue is full"
		task.Error = "Queue full"
		tm.triggerTaskUpdate(task)
		return taskID, fmt.Errorf("task queue is full")
	}
}

func (tm *TaskManager) Cancel(taskID string) error {
	tm.mu.Lock()
	task, exists := tm.tasks[taskID]
	tm.mu.Unlock()

	if !exists {
		return fmt.Errorf("task %s not found", taskID)
	}

	tm.mu.Lock()
	if task.Status == models.StatusRunning || task.Status == models.StatusQueued {
		if task.CancelFunc != nil {
			task.CancelFunc()
		}
		task.Status = models.StatusCancelled
		task.ResultSummary = "Cancelled by user"
		task.EndTime = time.Now()
		task.ElapsedTime = task.EndTime.Sub(task.StartTime)
		tm.mu.Unlock()
		tm.triggerTaskUpdate(task)
		return nil
	}
	tm.mu.Unlock()

	return fmt.Errorf("task is not running (status: %s)", task.Status)
}

func (tm *TaskManager) Delete(taskID string) error {
	tm.mu.Lock()
	task, exists := tm.tasks[taskID]
	if exists {
		// Cancel if running
		if task.Status == models.StatusRunning || task.Status == models.StatusQueued {
			if task.CancelFunc != nil {
				task.CancelFunc()
			}
		}
		delete(tm.tasks, taskID)
		tm.mu.Unlock()
		return nil
	}
	tm.mu.Unlock()
	return fmt.Errorf("task %s not found", taskID)
}

func (tm *TaskManager) GetTask(taskID string) (*models.Task, bool) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	t, ok := tm.tasks[taskID]
	if !ok {
		return nil, false
	}
	// Return a copy to prevent race conditions when reading in UI
	return tm.cloneTask(t), true
}

func (tm *TaskManager) GetTasks() []*models.Task {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	list := make([]*models.Task, 0, len(tm.tasks))
	for _, t := range tm.tasks {
		list = append(list, tm.cloneTask(t))
	}
	return list
}

func (tm *TaskManager) cloneTask(t *models.Task) *models.Task {
	return &models.Task{
		ID:            t.ID,
		Type:          t.Type,
		Target:        t.Target,
		Status:        t.Status,
		StartTime:     t.StartTime,
		EndTime:       t.EndTime,
		ElapsedTime:   t.ElapsedTime,
		Progress:      t.Progress,
		ResultSummary: t.ResultSummary,
		Error:         t.Error,
		Input:         t.Input,
		Result:        t.Result,
	}
}

func (tm *TaskManager) triggerTaskUpdate(t *models.Task) {
	tm.mu.RLock()
	cb := tm.onTaskUpdate
	var cloned *models.Task
	if cb != nil {
		cloned = tm.cloneTask(t)
	}
	tm.mu.RUnlock()

	if cb != nil {
		go cb(cloned)
	}
}

func (tm *TaskManager) worker(workerID int) {
	defer tm.wg.Done()

	for {
		select {
		case <-tm.ctx.Done():
			return
		case t, ok := <-tm.taskQueue:
			if !ok {
				return
			}

			tm.mu.Lock()
			// Check if cancelled while in queue
			if t.Status == models.StatusCancelled {
				tm.mu.Unlock()
				continue
			}

			// Setup context for the task execution
			taskCtx, cancel := context.WithCancel(tm.ctx)
			t.CancelFunc = cancel
			t.Status = models.StatusRunning
			t.StartTime = time.Now()
			t.ResultSummary = "Starting execution..."
			tool, _ := tm.tools[t.Type]
			tm.mu.Unlock()

			tm.triggerTaskUpdate(t)

			// Run tool
			res, err := tool.Run(taskCtx, t.Input, tm.eventsChan)

			tm.mu.Lock()
			// Make sure we check if it was cancelled during run
			if t.Status == models.StatusCancelled {
				cancel()
				tm.mu.Unlock()
				continue
			}

			t.EndTime = time.Now()
			t.ElapsedTime = t.EndTime.Sub(t.StartTime)
			t.Result = &res
			t.Progress = 1.0

			if err != nil {
				t.Status = models.StatusFailed
				t.Error = err.Error()
				t.ResultSummary = fmt.Sprintf("Error: %s", err.Error())
			} else {
				t.ResultSummary = res.Summary
				// Determine status based on health score
				if res.HealthScore >= 90 {
					t.Status = models.StatusSuccess
				} else if res.HealthScore >= 60 {
					t.Status = models.StatusWarning
				} else {
					t.Status = models.StatusFailed
				}
			}
			cancel() // Clean up task context
			tm.mu.Unlock()

			tm.triggerTaskUpdate(t)
		}
	}
}

func (tm *TaskManager) eventListener() {
	for {
		select {
		case <-tm.ctx.Done():
			return
		case ev, ok := <-tm.eventsChan:
			if !ok {
				return
			}

			// If it's a progress event, update the task in-memory
			if ev.Type == models.EventProgress {
				tm.mu.Lock()
				t, exists := tm.tasks[ev.TaskID]
				if exists && t.Status == models.StatusRunning {
					t.Progress = ev.Progress
					t.ResultSummary = ev.Message
				}
				tm.mu.Unlock()
				if exists {
					tm.triggerTaskUpdate(t)
				}
			}

			// Forward to global event listener
			tm.mu.RLock()
			cb := tm.onEvent
			tm.mu.RUnlock()
			if cb != nil {
				cb(ev)
			}
		}
	}
}
