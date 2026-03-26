package store

import (
	"Distributed-Task-Scheduler/internal/model"
	"Distributed-Task-Scheduler/internal/pkg/utils"
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type TaskRepository struct {
	db *sqlx.DB
}

func NewTaskRepository(db *sqlx.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) SaveTask(ctx context.Context, task *model.Task) (model.TaskStatus, error) {
	id := utils.GenerateTaskID()
	status := model.TaskStatusPending

	_, err := r.db.ExecContext(
		ctx,
		"INSERT INTO task(ID, Name, Cron_expr, Type, Payload, Timeout_seconds, Status) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		id, task.Name, task.Cron_expr, task.Type, task.Payload, task.Timeout_seconds, status,
	)
	if err != nil {
		return model.TaskStatusFailed, err
	}

	return status, nil
}

func (r *TaskRepository) DeleteTask(ctx context.Context, id uint64) error {
	var task model.Task
	err := r.db.GetContext(ctx, &task, "SELECT * FROM task WHERE id=$1", id)

	if err == sql.ErrNoRows { // Not exist: already executed or failed to be added
		return fmt.Errorf("Task %d not found", id)
	}
	if err != nil {
		return fmt.Errorf("Failed to query task %d: %w", id, err)
	}

	_, err = r.db.ExecContext(ctx, "DELETE FROM task WHERE id=$1", id)
	if err != nil {
		return fmt.Errorf("Failed to delete task %d", id)
	}

	return nil
}

func (r *TaskRepository) GetTask(ctx context.Context, id uint64) (*model.Task, error) {
	var task *model.Task
	err := r.db.GetContext(ctx, &task, "SELECT * FROM task WHERE id=$1", id)

	if err == sql.ErrNoRows { // Not exist: already executed or failed to be added
		return nil, fmt.Errorf("Task %d not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("Failed to query task %d: %w", id, err)
	}

	return task, nil
}

func (r *TaskRepository) GetPendingTasks(ctx context.Context) ([]*model.Task, error) {
	var num int64
	err := r.db.GetContext(ctx, &num, "SELECT COUNT(*) FROM task WHERE status=$1", model.TaskStatusPending)

	if err != nil {
		return nil, fmt.Errorf("Failed to query pending tasks: %w", err)
	}

	tasks := make([]*model.Task, num)

	err = r.db.GetContext(ctx, &tasks, "SELECT * FROM task WHERE status=$1", model.TaskStatusPending)
	if err != nil {
		return nil, fmt.Errorf("Failed to get all pending tasks: %w", err)
	}
	return tasks, nil
}

func (r *TaskRepository) UpdateTaskStatus(ctx context.Context, id uint64, status model.TaskStatus) (model.TaskStatus, error) {
	var task model.Task
	err := r.db.GetContext(ctx, &task, "SELECT * FROM task WHERE id=$1", id)

	if err != nil {
		return model.TaskStatusUnspecified, fmt.Errorf("Tried to update status for task %d but failed to get it: %w", id, err)
	}

	if task.Status != model.TaskStatusPending {
		return task.Status, fmt.Errorf("Task status already modified")
	}

	task.Status = status
	return task.Status, nil
}
