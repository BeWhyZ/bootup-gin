package env

import (
	"fmt"
	"os"

	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/pkg/constantx"

	glogrus "example.com/cc/pkg/grpc/logrus"
	"example.com/common/util/cleanup"

	"github.com/getsentry/raven-go"
	joonix "github.com/joonix/log"
	"github.com/sirupsen/logrus"
	"go.opencensus.io/trace"
	"google.golang.org/grpc/grpclog"

	ocwrapper_agent "example.com/hunter/oc-wrapper/agent"
)

type ConfigOpt func(config *conf.Config) error

func ConfigWithOpt(config *conf.Config, opts ...ConfigOpt) error {
	defaultOpts := []ConfigOpt{}

	if len(opts) != 0 {
		defaultOpts = append(defaultOpts, opts...)
	}

	for i, opt := range defaultOpts {
		if err := opt(config); err != nil {
			err = fmt.Errorf("init error: #%d %s", i, err.Error())
			return err
		}
		fmt.Printf("[env.Configure] config init: #%d\n", i)
	}
	return nil
}

func WithConfigLoggerOpt() ConfigOpt {
	return func(config *conf.Config) error {
		formatter := &joonix.FluentdFormatter{
			TimestampFormat: constantx.LoggerTimestampFormat,
		}

		// enable debug for non production env
		if config.Debug() {
			logrus.SetLevel(logrus.DebugLevel)
		} else {
			logrus.SetLevel(logrus.InfoLevel)
		}
		logrus.SetFormatter(formatter)
		logrus.SetOutput(os.Stdout)
		// set grpc ConfigLogger with custom logrus implemented grpclog.LoggerV2 interface
		grpclog.SetLoggerV2(glogrus.NewLoggerV2(logrus.StandardLogger()))

		return nil
	}
}

func WithConfigSentryOpt() ConfigOpt {
	return func(config *conf.Config) error {
		err := raven.SetDSN(config.SentryDSN)
		if err != nil {
			logrus.Errorf("[env.Configure] config sentry dsn: %s\n, err: %v", config.SentryDSN, err)
			return err
		}

		return nil
	}

}

func WithConfigTracingOpt() ConfigOpt {
	return func(config *conf.Config) error {
		// create exporter
		exporter, err := ocwrapper_agent.NewExporter()
		if err != nil {
			// maybe you should not let service crash here
			// event exporter create failed
			// do the error process you need here
			// instead of glog.Fatal
			return err
		}
		cleanup.Register(func() {
			if err := exporter.Stop(); err != nil {
				logrus.WithError(err).Errorf("exporter.Stop()")
			}
		})
		trace.RegisterExporter(exporter)
		trace.ApplyConfig(trace.Config{DefaultSampler: trace.AlwaysSample()})
		return nil
	}
}
