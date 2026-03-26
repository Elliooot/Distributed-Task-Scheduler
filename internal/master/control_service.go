package master

import (
	scheduler "Distributed-Task-Scheduler/api/proto"
	"context"
)

type AddTaskInput struct {
	TaskName       string
	CronExpr       string
	TaskType       scheduler.TaskType
	Payload        string
	TimeoutSeconds int64
}

type AddTaskOutput struct {
	TaskID     uint64
	TaskStatus scheduler.TaskStatus
}

type ControlService struct {
}

func NewControlService() *ControlService {
	return &ControlService{}
}

func (s *ControlService) AddTask(ctx context.Context, in *AddTaskInput) (*AddTaskOutput, error) {

}
