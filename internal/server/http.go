package server

import (
	"context"
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/getsentry/raven-go"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sirupsen/logrus"
	"example.com/cc/pkg/api/gin/middleware/sentry"
	"example.com/cc/pkg/api/gin/middleware/tag"
	"example.com/cc/pkg/api/gin/middleware/tracing"
	"example.com/pkg/go-kit/errorx"
	"example.com/platform/bootup/env"
	http_handler "example.com/platform/bootup/internal/handler/http"

	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/internal/metrics"
	"example.com/platform/bootup/pkg/closer"
	"example.com/platform/bootup/pkg/codes"
	"example.com/platform/bootup/pkg/middleware/auditlog"
)

type Server struct {
	httpSrv         *http.Server
	shutdownTimeout int
	closerFuncs     []closer.CloseFunc
	handler         *http_handler.Handler
	config          *conf.Config
	initOpts        []env.ConfigOpt
}

func NewServer(h *http_handler.Handler, cfg *conf.Config, opts []env.ConfigOpt, middleware *Middleware) *Server {
	err := env.ConfigWithOpt(cfg, opts...)
	if err != nil {
		logrus.WithError(err).Error("Server init failed")
	}
	router := gin.New()

	// add Tag, tracing, cors, auditLog, sentry middleware to each request
	router.
		Use(tag.Tag).
		Use(tracing.OCTracing(true, true)). // dependency on tag
		Use(cors.New(conf.NewCorsConfig(cfg))).
		Use(auditlog.Auditlog(false, 1024)).
		Use(sentry.Recovery(raven.DefaultClient,
			func(c *gin.Context, rval interface{}) {
				stack := debug.Stack()
				msg := fmt.Sprintf("panic: %v\nstack:\n%s", rval, stack)
				http_handler.WriteToResponse(c, false, errorx.WithCode(codes.ErrPanic, msg, ""), nil)
			}, nil,
		))

	SetupRouter(router, h, middleware)

	var handler http.Handler = router
	// metrics
	handler = promhttp.InstrumentHandlerCounter(
		metrics.HttpRequestsTotal, promhttp.InstrumentHandlerDuration(metrics.HttpRequestDuration, handler),
	)

	return &Server{
		httpSrv: &http.Server{
			Addr:    cfg.HTTP.Addr,
			Handler: handler,
		},
		shutdownTimeout: cfg.HTTP.ShutdownTimeoutMillisecond,
		config:          cfg,
		handler:         h,
		initOpts:        opts,
	}
}

func (s *Server) Run() error {
	go func() {
		logrus.Infof("HTTP server listen: %s", s.httpSrv.Addr)
		if err := s.httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logrus.WithError(err).Errorf("start http server failed")
		}
	}()
	return nil
}

func (s *Server) Init() error {
	err, closerFunc := metrics.StartMetricsServer(s.config)
	if err != nil {
		logrus.WithError(err).Error("Server init failed")
		return err
	}

	s.closerFuncs = append(s.closerFuncs, closerFunc)

	s.closerFuncs = append(s.closerFuncs, func() error {
		ctxT, cancel := context.WithTimeout(context.TODO(), time.Millisecond*time.Duration(s.shutdownTimeout))
		defer cancel()
		err = s.httpSrv.Shutdown(ctxT)
		if err != nil {
			logrus.WithError(err).Error("Server shutdown failed")
		}

		return nil
	})

	return nil
}

func (s *Server) Stop() {
	for _, closeFunc := range s.closerFuncs {
		err := closeFunc()
		if err != nil {
			logrus.WithError(err).Errorf("close http server failed")
		}
	}
}
