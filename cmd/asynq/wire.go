//go:build wireinject
// +build wireinject

package main

import (
	"example.com/platform/bootup/internal/server"

	"github.com/google/wire"
)

func InitializeAsynqServer() *server.AsynqServer {

	wire.Build(
		// server
		server.AsynqServerProvider,
		NewEnvOptions,
	)

	return &server.AsynqServer{}
}
