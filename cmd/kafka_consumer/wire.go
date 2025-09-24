//go:build wireinject
// +build wireinject

package main

import (
	"os"

	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/env"
	"example.com/platform/bootup/internal/server"

	"github.com/google/wire"
)

func InitializeKafkaServer() *server.KafkaServer {

	wire.Build(server.KafkaServerProvider, NewEnvOptions)

	return &server.KafkaServer{}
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
