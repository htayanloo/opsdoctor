package task

import (
	"context"
	"strings"
	"testing"
	"time"

	"opsdoctor/internal/tools/mocktool"
	"opsdoctor/pkg/models"
)

func TestTaskManagerSubmitAndExecute(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tm := NewTaskManager(2, ctx)
	tool := mocktool.NewMockTool("Ping Doctor")
	tm.RegisterTool("Ping Doctor", tool)

	successChan := make(chan *models.Task, 10)
	tm.RegisterCallbacks(
		func(task *models.Task) {
			if task.Status == models.StatusSuccess {
				successChan <- task
			}
		},
		func(ev models.Event) {},
	)

	tm.Start()
	defer tm.Stop()

	input := models.Input{
		"target":       "1.1.1.1",
		"duration":     1, // 1 second run
		"final_status": "Success",
	}

	taskID, err := tm.Submit("Ping Doctor", "1.1.1.1", input)
	if err != nil {
		t.Fatalf("Failed to submit task: %v", err)
	}

	if taskID == "" {
		t.Errorf("Expected non-empty task ID")
	}

	var lastTaskState *models.Task
	select {
	case lastTaskState = <-successChan:
	case <-time.After(3 * time.Second):
		t.Fatalf("Timeout waiting for task success")
	}

	if lastTaskState == nil {
		t.Fatalf("Task did not complete successfully in time")
	}

	if lastTaskState.Status != models.StatusSuccess {
		t.Errorf("Expected task status to be Success, got %s", lastTaskState.Status)
	}

	if lastTaskState.Result == nil {
		t.Fatalf("Expected task result to be populated")
	}

	if lastTaskState.Result.HealthScore != 100 {
		t.Errorf("Expected health score to be 100, got %d", lastTaskState.Result.HealthScore)
	}
}

func TestTaskManagerCancel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tm := NewTaskManager(2, ctx)
	tool := mocktool.NewMockTool("Ping Doctor")
	tm.RegisterTool("Ping Doctor", tool)

	cancelChan := make(chan *models.Task, 10)
	tm.RegisterCallbacks(
		func(task *models.Task) {
			if task.Status == models.StatusCancelled {
				select {
				case cancelChan <- task:
				default:
				}
			}
		},
		func(ev models.Event) {},
	)

	tm.Start()
	defer tm.Stop()

	input := models.Input{
		"target":       "8.8.8.8",
		"duration":     4, // 4 seconds long
		"final_status": "Success",
	}

	taskID, err := tm.Submit("Ping Doctor", "8.8.8.8", input)
	if err != nil {
		t.Fatalf("Failed to submit task: %v", err)
	}

	// Wait slightly and cancel
	time.Sleep(500 * time.Millisecond)

	err = tm.Cancel(taskID)
	if err != nil {
		t.Fatalf("Failed to cancel task: %v", err)
	}

	var cancelledTask *models.Task
	select {
	case cancelledTask = <-cancelChan:
	case <-time.After(3 * time.Second):
		t.Fatalf("Timeout waiting for task cancellation")
	}

	if cancelledTask == nil {
		t.Errorf("Expected task to be cancelled, got nil")
	}
}

func TestTaskManagerInvalidTool(t *testing.T) {
	ctx := context.Background()
	tm := NewTaskManager(1, ctx)
	_, err := tm.Submit("NonExistentTool", "localhost", nil)
	if err == nil {
		t.Errorf("Expected error when submitting unregistered tool type")
	} else if !strings.Contains(err.Error(), "not registered") {
		t.Errorf("Expected not registered error, got: %v", err)
	}
}
