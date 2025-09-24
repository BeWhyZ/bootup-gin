//go:generate mockgen -package mocks --destination ./mocks/task.go . TaskSubmit
package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"example.com/pkg/go-kit/errorx"
	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/pkg/codes"
	"example.com/platform/bootup/pkg/constantx"
	"example.com/platform/bootup/pkg/tracex"
	"example.com/platform/bootup/util"
	"github.com/hibiken/asynq"
	"github.com/spf13/cast"
)

type TaskSubmit interface {

	// coursedb 更新
	SubmitCourseUpdated(ctx context.Context, versionTimestampUsec int64, hasNewLesson bool) error
}

func NewTaskSubmitter(config *conf.Config) TaskSubmit {
	return &submitterImpl{
		asynqClient: asynq.NewClient(NewRedisClientOpt(config)),
	}
}

func NewRedisClientOpt(cfg *conf.Config) asynq.RedisConnOpt {
	return asynq.RedisClientOpt{
		Addr: cfg.RedisAddr(),
		DB:   cfg.RedisDBNum(),
	}
}

var _ TaskSubmit = (*submitterImpl)(nil)

type submitterImpl struct {
	asynqClient *asynq.Client
}

func StringForTaskInfo(info *asynq.TaskInfo) string {
	if info == nil {
		return "nil"
	}
	return fmt.Sprintf("asynq task info: id=%s, type=%s, queue=%s, state=%s, payload=%s, retry=%d/%d, lastErr=%s, completedAt=%v",
		info.ID, info.Type, info.Queue, info.State, string(info.Payload), info.Retried, info.MaxRetry, info.LastErr, info.CompletedAt)
}

func StringForTask(t *asynq.Task) string {
	if t == nil {
		return "nil"
	}
	return fmt.Sprintf("asynq task: type=%s, payload=%s", t.Type(), string(t.Payload()))
}

func (t *submitterImpl) SubmitCourseUpdated(ctx context.Context, versionTimestampUsec int64, hasNewLesson bool) error {
	// 保证tracing存在
	ctx = util.MakeNewContextFromOldOne(ctx)
	trace := tracex.Extract(ctx)

	pl := CourseUpdatedPayload{
		VersionTimestampUsec: versionTimestampUsec,
		HasNewLesson:         hasNewLesson,
	}
	pl.SetSpanInfoToSelf(ctx)
	payload, err := json.Marshal(pl)
	if err != nil {
		trace.WithError(err).Error("json.Marshal failed for CourseUpdatedPayload")
		err = errorx.WrapC(err, errorx.ErrEncodingJSON, "json.Marshal failed for CourseUpdatedPayload")
		return err
	}
	info, err := t.asynqClient.EnqueueContext(
		ctx,
		asynq.NewTask(constantx.TaskTypeCourseUpdated.String(), payload),
		asynq.Queue(constantx.TaskQueueImmediate.String()),
		asynq.MaxRetry(3),
		asynq.TaskID(cast.ToString(versionTimestampUsec)),
	)
	if err != nil {
		if errors.Is(err, asynq.ErrTaskIDConflict) {
			trace.WithError(err).Warn("asynq.ErrTaskIDConflict for TaskTypeCourseUpdated")
			return nil
		}
		trace.WithError(err).Error("asynq.NewTask failed for TaskTypeCourseUpdated")
		err = errorx.WrapC(err, codes.ErrCreateTask, "asynq.NewTask failed for TaskTypeCourseUpdated")
		return err
	}
	trace.Infof("[EnqueueContext] success for TaskTypeCourseUpdated: %s", StringForTaskInfo(info))
	return nil
}
