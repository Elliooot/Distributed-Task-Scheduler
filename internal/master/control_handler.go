package master

import (
	scheduler "Distributed-Task-Scheduler/api/proto"
	"context"
)

type ControlHandler struct {
	scheduler.UnimplementedControlServiceServer
	controlService *ControlService
}

func NewControlHandler(controlService *ControlService) *ControlHandler {
	return &ControlHandler{
		controlService: controlService,
	}
}

func (h *ControlHandler) AddTask(ctx context.Context, req *scheduler.AddTaskRequest) (*scheduler.AddTaskResponse, error) {
	out, err := h.controlService.AddTask(ctx, &AddTaskInput{
		TaskName:       req.Name,
		CronExpr:       req.CronExpr,
		TaskType:       req.TaskType,
		Payload:        req.Payload,
		TimeoutSeconds: req.TimeoutSeconds,
	})
	if err != nil {
		return nil, err
	}
	return &scheduler.AddTaskResponse{
		TaskId:     out.TaskID,
		TaskStatus: out.TaskStatus,
	}, nil
}
