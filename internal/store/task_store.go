package store

import (
	"Distributed-Task-Scheduler/internal/model"
	"context"
)

type TaskStore interface {
	SaveTask(ctx context.Context, task *model.Task) (model.Task, error)
	DeleteTask(ctx context.Context, id uint64) error
	GetTask(ctx context.Context, id uint64) (*model.Task, error)
	GetPendingTasks(ctx context.Context) ([]*model.Task, error)
	// For worker/master to update task status
	UpdateTaskStatus(ctx context.Context, id uint64, status model.TaskStatus) (model.TaskStatus, error)
}
