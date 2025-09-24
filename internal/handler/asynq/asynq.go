package asynq

import (
	"github.com/google/wire"
	cron_hander "example.com/platform/bootup/internal/handler/asynq/cron"
	task_hander "example.com/platform/bootup/internal/handler/asynq/task"
)

var Provider = wire.NewSet(cron_hander.Provider, task_hander.Provider)
