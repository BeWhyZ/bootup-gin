package task

import (
	"context"

	"example.com/platform/bootup/internal/service"
	"github.com/google/wire"
	"github.com/hibiken/asynq"
)

var Provider = wire.NewSet(New)

type Handler interface {
	LessonFinished(ctx context.Context, task *asynq.Task) error
	CourseUpdated(ctx context.Context, task *asynq.Task) error
	NewLessonsForUserLessonList(ctx context.Context, task *asynq.Task) error
}
type handlerImpl struct {
	bootupService *service.BootupImpl
}

func New(bootupService *service.BootupImpl) Handler {
	return &handlerImpl{
		bootupService: bootupService,
	}
}

func (h *handlerImpl) LessonFinished(ctx context.Context, task *asynq.Task) error {
	// 更新每日任务的状态
	return nil
}

func (h *handlerImpl) CourseUpdated(ctx context.Context, task *asynq.Task) error {
	return nil
}

func (h *handlerImpl) NewLessonsForUserLessonList(ctx context.Context, task *asynq.Task) error {
	return nil
}
