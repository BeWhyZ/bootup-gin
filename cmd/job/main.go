package main

import (
	"os"

	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/env"

	"github.com/sirupsen/logrus"
)

func main() {
	userDailyTaskCmdFlags()
	if err := rootCmd.Execute(); err != nil {
		logrus.WithError(err).Fatal("command execute failed")
	}
}

func NewEnvOptions() []env.ConfigOpt {

	appEnv := os.Getenv("APP_ENV")
	if !conf.AppMode(appEnv).IsLocal() {
		return []env.ConfigOpt{
			env.WithConfigLoggerOpt(),
		}
	}

	return []env.ConfigOpt{
		env.WithConfigLoggerOpt(),
	}
}
