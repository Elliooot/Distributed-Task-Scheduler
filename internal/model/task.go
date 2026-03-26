package model

type TaskType int32
type TaskStatus int32

const (
	TaskTypeUnspecified TaskType = 0
	TaskTypeShell       TaskType = 1
	TaskTypeHttp        TaskType = 2
	TaskTypeFunc        TaskType = 3

	TaskStatusUnspecified TaskStatus = 0
	TaskStatusPending     TaskStatus = 1
	TaskStatusRunning     TaskStatus = 2
	TaskStatusSuccess     TaskStatus = 3
	TaskStatusFailed      TaskStatus = 4
)

type Task struct {
	ID              uint64
	Name            string
	Cron_expr       string
	Type            TaskType
	Payload         string
	Timeout_seconds int64
	Status          TaskStatus
}
