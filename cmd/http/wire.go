//go:build wireinject
// +build wireinject

package main

import (
	"example.com/platform/bootup/internal/server"

	"github.com/google/wire"
)

func InitializeHttpServer() *server.Server {

	wire.Build(server.HttpServerProvider, NewEnvOptions)

	return &server.Server{}
}
