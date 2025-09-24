package metrics

import (
	"context"
	"net/http"
	"time"

	"github.com/pkg/errors"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sirupsen/logrus"
	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/pkg/closer"

	gprometheus "github.com/grpc-ecosystem/go-grpc-prometheus"
)

const (
	shutdownTimeoutMillisec = 500
)

func StartMetricsServer(conf *conf.Config) (error, closer.CloseFunc) {
	if conf.MetricsEnable() {
		var server *http.Server
		go func(metricsAddr string) {
			logrus.Infof("Metrics server listen %s", metricsAddr)
			gprometheus.EnableHandlingTimeHistogram()
			mux := &http.ServeMux{}
			mux.Handle("/metrics", promhttp.Handler())
			server = &http.Server{
				Addr:    metricsAddr,
				Handler: mux,
			}
			if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				logrus.Fatalf("metrics server listen: %s", err)
			}
		}(conf.Metrics.Addr)
		return nil, func() error {
			ctx, cancel := context.WithTimeout(context.TODO(), time.Millisecond*shutdownTimeoutMillisec)
			defer cancel()
			return server.Shutdown(ctx)
		}
	}
	return nil, closer.NopClose
}
