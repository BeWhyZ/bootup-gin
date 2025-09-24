package cron

import (
	"context"
	"time"

	"example.com/platform/bootup/conf"
	"github.com/google/wire"
	"github.com/hibiken/asynq"

	"example.com/platform/bootup/internal/service"
)

var Provider = wire.NewSet(New)

type Handler struct {
	bootupService *service.BootupImpl
	config        *conf.Config
}

func New(bootupService *service.BootupImpl, config *conf.Config) *Handler {
	return &Handler{
		bootupService: bootupService,
		config:        config,
	}
}

func (h *Handler) GenerateUserDailyTask(ctx context.Context, task *asynq.Task) error {

	return nil
}

func (h *Handler) GenerateUserDailyTaskByDate(dt time.Time, userIDs []uint64) error {

	return nil
}
