//go:build wireinject
// +build wireinject

package main

import (
	"example.com/platform/bootup/internal/data"
	grpc_handler "example.com/platform/bootup/internal/handler/grpc"
	"example.com/platform/bootup/internal/server"
	"example.com/platform/bootup/internal/service"

	"github.com/google/wire"
)

func InitializeGRPCServer() *server.GRPCServer {
	wire.Build(
		server.GRPCServerProvider,
		NewEnvOptions,

		grpc_handler.Provider,
		service.Provider,
		data.Provider,
	)
	return &server.GRPCServer{}
}
