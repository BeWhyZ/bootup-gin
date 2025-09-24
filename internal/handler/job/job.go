package job

import (
	"fmt"
	"time"

	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/internal/handler/asynq/cron"
	"example.com/platform/bootup/internal/service"
	"example.com/platform/bootup/util"
	"github.com/google/wire"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cast"
	"github.com/spf13/pflag"
)

var Provider = wire.NewSet(cron.Provider, NewJob)

type JobHandler struct {
	bootupUseCase *service.BootupImpl
	config        *conf.Config
	cronHandler   *cron.Handler
}

// flags
const (
	UserDailyTaskDateStart = "date-start"
	UserDailyTaskDays      = "days"
	UserDailyTaskUseIDs    = "use-ids"
	SessionID              = "session-id"
)

func NewJob(bootupRepo *service.BootupImpl, cronHandler *cron.Handler, config *conf.Config) *JobHandler {
	return &JobHandler{
		bootupUseCase: bootupRepo,
		config:        config,
		cronHandler:   cronHandler,
	}
}

func (job *JobHandler) GenUserDailyTask(flags *pflag.FlagSet) error {
	return nil
}

func (job *JobHandler) DataMigration(flags *pflag.FlagSet) error {

	return nil
}
