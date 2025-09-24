package util

import (
	"time"

	grpc_opentracing "github.com/grpc-ecosystem/go-grpc-middleware/tracing/opentracing"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	ocwrapper_grpc "example.com/hunter/oc-wrapper/grpc"
)

func NewConn(host string, dialTimeoutInSec uint, RetryTimeoutInSec uint, Attempt uint) (*grpc.ClientConn, error) {
	if dialTimeoutInSec == 0 {
		dialTimeoutInSec = 10
	}
	if RetryTimeoutInSec == 0 {
		RetryTimeoutInSec = 5
	}

	if Attempt == 0 {
		Attempt = 3
	}

	retryTimeout := time.Duration(dialTimeoutInSec) * time.Second
	dialTimeout := time.Duration(dialTimeoutInSec) * time.Second
	info := ocwrapper_grpc.NewClientCustomInfo()
	grpcClientHandler := ocwrapper_grpc.NewClientExtHandler(info)

	opts := []grpc.DialOption{
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                dialTimeout,
			Timeout:             retryTimeout,
			PermitWithoutStream: true,
		}),
		grpc.WithStatsHandler(grpcClientHandler),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpc_opentracing.UnaryClientInterceptor()),
		grpc.WithStreamInterceptor(grpc_opentracing.StreamClientInterceptor()),
	}
	conn, err := grpc.NewClient(host, opts...)
	if err != nil {
		return nil, err
	}

	return conn, nil
}
