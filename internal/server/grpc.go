package server

import (
	"net"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"example.com/cc/pkg/grpc/middleware/tracing"
	v1 "example.com/platform/bootup/api/order/service/v1"
	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/env"
	rpc_handler "example.com/platform/bootup/internal/handler/grpc"
	"example.com/platform/bootup/pkg/closer"
	"example.com/platform/bootup/pkg/tracex"

	gmiddleware "github.com/grpc-ecosystem/go-grpc-middleware"
	glogrus "github.com/grpc-ecosystem/go-grpc-middleware/logging/logrus"
	ctxtags "github.com/grpc-ecosystem/go-grpc-middleware/tags"
	gprometheus "github.com/grpc-ecosystem/go-grpc-prometheus"
	gsentry "example.com/cc/pkg/grpc/middleware/sentry"
	ocgrpc "example.com/hunter/oc-wrapper/grpc"
)

type GRPCServer struct {
	server      *grpc.Server
	conf        *conf.Config
	closerFuncs []closer.CloseFunc
}

// NewGRPCServer 创建GRPC Serve
func NewGRPCServer(conf *conf.Config, opts []env.ConfigOpt, h *rpc_handler.Order) *GRPCServer {
	err := env.ConfigWithOpt(conf, opts...)
	if err != nil {
		logrus.WithError(err).Error("Server init failed")
	}
	unaryMW := []grpc.UnaryServerInterceptor{
		ctxtags.UnaryServerInterceptor(),
		tracing.UnaryServerInjectTracingIntoTags(),
		glogrus.UnaryServerInterceptor(logrus.NewEntry(logrus.StandardLogger())),
		gsentry.UnaryServerSentryError(tracex.ErrorFilter),
		gprometheus.UnaryServerInterceptor,
	}
	streamMW := []grpc.StreamServerInterceptor{
		ctxtags.StreamServerInterceptor(),
		tracing.StreamServerInjectTracingIntoTags(),
		glogrus.StreamServerInterceptor(logrus.NewEntry(logrus.StandardLogger())),
		gsentry.StreamServerSentryError(tracex.ErrorFilter),
		gprometheus.StreamServerInterceptor,
	}

	server := grpc.NewServer(
		grpc.StatsHandler(ocgrpc.NewServerExtHandler(ocgrpc.NewServerCustomInfo())),
		grpc.UnaryInterceptor(gmiddleware.ChainUnaryServer(unaryMW...)),
		grpc.StreamInterceptor(gmiddleware.ChainStreamServer(streamMW...)),
		grpc.MaxSendMsgSize(10*1024*1024),
		grpc.MaxRecvMsgSize(10*1024*1024),
	)
	gprometheus.EnableHandlingTimeHistogram()

	// pb register server
	// example

	v1.RegisterOrderServiceServer(server, h)
	return &GRPCServer{
		server: server,
		conf:   conf,
	}
}

// StartGrpcServer
func (s *GRPCServer) Run() error {
	conn, err := net.Listen("tcp", s.conf.GRPCAddr)
	if err != nil {
		return errors.Wrapf(err, "listen [%s] failed", s.conf.GRPCAddr)
	}
	go func() {
		logrus.Infof("GRPC auth server listen %s, running in %s mode", s.conf.GRPCAddr, s.conf.Mode)
		if err := s.server.Serve(conn); err != nil {
			logrus.Fatalf("GRPC server listen: %s", err)
		}
	}()

	closerFunc := func() error {
		s.server.GracefulStop()
		return nil
	}
	s.closerFuncs = append(s.closerFuncs, closerFunc)
	return nil
}

func (s *GRPCServer) Init() error {
	return nil
}

func (s *GRPCServer) Stop() {
	for _, closerFunc := range s.closerFuncs {
		closerFunc()
	}
}
