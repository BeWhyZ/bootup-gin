package server

import (
	"github.com/google/wire"
	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/internal/data"
	"example.com/platform/bootup/internal/handler/asynq"
	http_handler "example.com/platform/bootup/internal/handler/http"
	"example.com/platform/bootup/internal/handler/job"
	"example.com/platform/bootup/internal/handler/kafka"
	"example.com/platform/bootup/internal/service"
	"example.com/platform/bootup/pkg/tracex"
)

var (
	AsynqServerProvider = wire.NewSet(
		// self
		NewAsynqServer,

		// config
		conf.ConfigProvider,

		// data
		data.Provider,

		// handler
		asynq.Provider,

		// service
		service.Provider,

		// logger
		tracex.NewLogger,
	)

	GRPCServerProvider = wire.NewSet(
		conf.ConfigProvider,
		NewGRPCServer,

		// logger
		tracex.NewLogger,
	)

	HttpServerProvider = wire.NewSet(
		// config
		conf.ConfigProvider,

		// data
		data.Provider,

		// service
		service.Provider,

		// self
		NewServer,

		// middleware
		NewMiddleware,
		// handler
		http_handler.Provider,

		// logger
		tracex.NewLogger,
	)

	JobProvider = wire.NewSet(job.Provider, NewJobServer, conf.ConfigProvider, service.Provider, data.Provider, tracex.NewLogger)

	KafkaServerProvider = wire.NewSet(
		conf.ConfigProvider,
		kafka.Provider,
		NewKafkaServer,
		service.Provider,
		data.Provider,

		// logger
		tracex.NewLogger,
	)
)
