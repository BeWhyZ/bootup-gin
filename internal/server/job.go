package server

import (
	"github.com/sirupsen/logrus"
	"github.com/spf13/pflag"
	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/env"
	"example.com/platform/bootup/internal/handler/job"
)

const (
	UserDailyTask = "user-daily-task"
	DataMigration = "data-migration"
)

type JobServer struct {
	initOpts   []env.ConfigOpt
	config     *conf.Config
	jobHandler map[string]func(set *pflag.FlagSet) error
}

func NewJobServer(jobHandler *job.JobHandler, config *conf.Config, initOpts []env.ConfigOpt) *JobServer {
	return &JobServer{
		initOpts: initOpts,
		config:   config,
		jobHandler: map[string]func(set *pflag.FlagSet) error{
			UserDailyTask: jobHandler.GenUserDailyTask,
			DataMigration: jobHandler.DataMigration,
		},
	}
}

func (s *JobServer) Init() error {
	err := env.ConfigWithOpt(s.config, s.initOpts...)
	if err != nil {
		logrus.WithError(err).Error("Server init failed")
		return err
	}

	return nil
}

func (s *JobServer) Run(taskName string, set *pflag.FlagSet) error {
	err := s.jobHandler[taskName](set)
	if err != nil {
		return err
	}

	return nil
}
