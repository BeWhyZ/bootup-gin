package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/hibiken/asynq"
	"github.com/hibiken/asynqmon"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/sirupsen/logrus"

	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/env"
	"example.com/platform/bootup/internal/metrics"
	"example.com/platform/bootup/pkg/closer"
	"example.com/platform/bootup/pkg/constantx"
	"example.com/platform/bootup/util"

	cron_hander "example.com/platform/bootup/internal/handler/asynq/cron"
	task_hander "example.com/platform/bootup/internal/handler/asynq/task"
)

type AsynqServer struct {
	server      *asynq.Server
	scheduler   *asynq.Scheduler
	config      *conf.Config
	cronHandler *cron_hander.Handler
	taskHandler task_hander.Handler
	initOpts    []env.ConfigOpt
	closerFuncs []closer.CloseFunc
}

func NewAsynqServer(c *conf.Config, cornHandler *cron_hander.Handler, taskHandler task_hander.Handler, opts []env.ConfigOpt) *AsynqServer {
	err := env.ConfigWithOpt(c, opts...)
	if err != nil {
		logrus.Fatalf("asynq server init failed, err = %v", err)
	}

	redisClientOpt := asynq.RedisClientOpt{
		Addr: c.RedisAddr(),
		DB:   c.RedisDBNum(),
	}
	srv := asynq.NewServer(
		redisClientOpt,
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				constantx.TaskQueueHelixQueue.String(): 1,
				constantx.TaskQueueImmediate.String():  10,
				constantx.TaskQueueUrgent.String():     7,
				constantx.TaskQueueHigh.String():       5,
				constantx.TaskQueueDefault.String():    3,
				constantx.TaskQueueLow.String():        1,
				constantx.TaskQueueBatch.String():      1,
			},
			RetryDelayFunc: func(n int, e error, t *asynq.Task) time.Duration {
				return 10 * time.Second
			},
			Logger: logrus.StandardLogger(),
		},
	)

	scheduler := asynq.NewScheduler(redisClientOpt, &asynq.SchedulerOpts{Location: util.CSTLocation})

	return &AsynqServer{
		server:      srv,
		scheduler:   scheduler,
		config:      c,
		taskHandler: taskHandler,
		cronHandler: cornHandler,
		initOpts:    opts,
	}
}

func (s *AsynqServer) Start() {
	mux := asynq.NewServeMux()
	mux.Use(metricsMiddleware, errorFmtMiddleware)
	mux.HandleFunc(constantx.TaskTypeLessonFinished.String(), s.taskHandler.LessonFinished)
	mux.HandleFunc(constantx.TaskTypeCourseUpdated.String(), s.taskHandler.CourseUpdated)
	mux.HandleFunc(constantx.TaskTypeNewLessonsForUserLessonList.String(), s.taskHandler.NewLessonsForUserLessonList)
	mux.HandleFunc(constantx.TaskTypeCronUserDailyTask.String(), s.cronHandler.GenerateUserDailyTask)

	go func() {
		entryID, err := s.scheduler.Register(s.config.CronTasksSchedule.UserDailyTask, asynq.NewTask(
			constantx.TaskTypeCronUserDailyTask.String(),
			nil,
		), asynq.Queue(constantx.TaskQueueHelixQueue.String()))
		if err != nil {
			logrus.Fatalf("sync status scheduler register userDailyTask failed,err = %v", err)
		}
		logrus.Infof("sync status register userDailyTask success,entry_id = %v", entryID)
		if err = s.scheduler.Run(); err != nil {
			logrus.Fatal("sync status scheduler run failed", "err", err)
		}
	}()

	go func() {
		monitorH := asynqmon.New(asynqmon.Options{
			RootPath: "/monitoring",
			RedisConnOpt: asynq.RedisClientOpt{
				Addr: s.config.RedisAddr(),
				DB:   s.config.RedisDBNum(),
			},
		})
		http.Handle(monitorH.RootPath()+"/", monitorH)
		if err := http.ListenAndServe(":8081", nil); err != nil {
			logrus.Error("monitor init failed", "err", err)
		}
	}()
	if err := s.server.Start(mux); err != nil {
		logrus.Error("server down", "err", err.Error())
	}

}

func (s *AsynqServer) Init() error {
	err, closerFunc := metrics.StartMetricsServer(s.config)
	if err != nil {
		logrus.Fatalf("asynq server init failed, err = %v", err)
		return err
	}

	s.closerFuncs = append(s.closerFuncs, closerFunc)

	s.closerFuncs = append(s.closerFuncs, func() error {
		s.server.Stop()
		s.server.Shutdown()

		return nil
	})

	return nil
}

func (s *AsynqServer) Stop() {
	for _, closeFunc := range s.closerFuncs {
		err := closeFunc()
		if err != nil {
			logrus.Errorf("close asynq server failed, err = %v", err)
		}
	}
}

func errorFmtMiddleware(h asynq.Handler) asynq.Handler {
	return asynq.HandlerFunc(func(ctx context.Context, t *asynq.Task) error {
		err := h.ProcessTask(ctx, t)
		if err != nil {
			err = fmt.Errorf("%+v", err)
			return err
		}
		return nil
	})
}

// Metrics variables.
var (
	processedCounter = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "processed_tasks_total",
			Help: "The total number of processed tasks",
		},
		[]string{"task_type"},
	)

	failedCounter = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "failed_tasks_total",
			Help: "The total number of times processing failed",
		},
		[]string{"task_type"},
	)

	inProgressGauge = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "in_progress_tasks",
			Help: "The number of tasks currently being processed",
		},
		[]string{"task_type"},
	)
)

func metricsMiddleware(next asynq.Handler) asynq.Handler {
	return asynq.HandlerFunc(func(ctx context.Context, t *asynq.Task) error {
		inProgressGauge.WithLabelValues(t.Type()).Inc()
		err := next.ProcessTask(ctx, t)
		inProgressGauge.WithLabelValues(t.Type()).Dec()
		if err != nil {
			failedCounter.WithLabelValues(t.Type()).Inc()
		}
		processedCounter.WithLabelValues(t.Type()).Inc()
		return err
	})
}
