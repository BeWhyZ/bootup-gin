package main

import (
	"os"
	"os/signal"
	"syscall"

	"example.com/common/util/cleanup"
	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/env"

	"github.com/sirupsen/logrus"
)

func main() {
	srv := InitializeGRPCServer()

	if err := srv.Init(); err != nil {
		logrus.Fatalf(" server.Init failed,err = %v", err)
	}

	if err := srv.Run(); err != nil {
		logrus.Fatalf(" server.Run failed,err = %v", err)
	}
	// Wait for interrupt signal to gracefully shutdown the server with a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	signal.Reset(os.Interrupt, syscall.SIGTERM, syscall.SIGKILL)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM, syscall.SIGKILL)
	<-quit
	logrus.Info("server shutdown...")
	srv.Stop()
	cleanup.Run()
	logrus.Info("server stopped")
}

func NewEnvOptions() []env.ConfigOpt {

	appEnv := os.Getenv("APP_ENV")
	if !conf.AppMode(appEnv).IsLocal() {
		return []env.ConfigOpt{
			env.WithConfigLoggerOpt(),
			env.WithConfigSentryOpt(),
			env.WithConfigTracingOpt(),
		}
	}

	return []env.ConfigOpt{
		env.WithConfigLoggerOpt(),
	}
}
