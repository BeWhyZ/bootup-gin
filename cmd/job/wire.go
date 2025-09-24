//go:build wireinject
// +build wireinject

package main

import (
	"example.com/platform/bootup/internal/server"

	"github.com/google/wire"
)

func InitializeJobServer() *server.JobServer {

	wire.Build(NewEnvOptions, server.JobProvider)

	return &server.JobServer{}
}
