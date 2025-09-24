package server

import (
	"context"

	"example.com/platform/bootup/cmd/util"
	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/env"
	kafka_handler "example.com/platform/bootup/internal/handler/kafka"
	"example.com/platform/bootup/internal/metrics"
	"example.com/platform/bootup/pkg/closer"
	"example.com/platform/bootup/pkg/kafka"

	tag "github.com/grpc-ecosystem/go-grpc-middleware/tags"
	"github.com/sirupsen/logrus"
)

type KafkaServer struct {
	config           *conf.Config
	consumerManagers []*kafka.ConsumerManager
	closerFuncs      []closer.CloseFunc
	initOpts         []env.ConfigOpt
}

func NewKafkaServer(c *conf.Config, h kafka_handler.KafkaConsumerManagers, opts []env.ConfigOpt) *KafkaServer {
	err := env.ConfigWithOpt(c, opts...)
	if err != nil {
		logrus.Fatalf("kafka server init failed, err = %v", err)
	}
	payConsumerManager := newPayConsumerManager(c, h)
	server := &KafkaServer{
		config:   c,
		initOpts: opts,
	}

	server.consumerManagers = append(server.consumerManagers, payConsumerManager)
	return server
}

func newPayConsumerManager(c *conf.Config, managers kafka_handler.KafkaConsumerManagers) *kafka.ConsumerManager {
	m, err := kafka.NewConsumerManager(
		c.Kafka.PayToLMS.Addrs,
		c.Kafka.PayToLMS.Version,
		c.Kafka.PayToLMS.Topic,
		c.Kafka.PayToLMS.ConsumerGroup,
		c.Kafka.PayToLMS.SASL,
		c.Kafka.PayToLMS.Username,
		c.Kafka.PayToLMS.Password,
		managers.PayToLMSHandler,
	)
	if err != nil {
		panic(err)
	}

	return m
}

func (s *KafkaServer) Start() {
	ctx := context.Background()
	ctx = tag.SetInContext(ctx, tag.NewTags())
	for _, consumerManager := range s.consumerManagers {
		go func(cm *kafka.ConsumerManager) {
			err := cm.Run(ctx)
			if err != nil {
				logrus.WithError(err).Error()
				util.Exit(err, false)
			}
		}(consumerManager)
	}
}

func (s *KafkaServer) Init() error {
	err, closerFunc := metrics.StartMetricsServer(s.config)
	if err != nil {
		logrus.WithError(err).Error("Server init failed")
		return err
	}

	s.closerFuncs = append(s.closerFuncs, closerFunc)

	for _, consumerManager := range s.consumerManagers {
		s.closerFuncs = append(s.closerFuncs, consumerManager.Close)
	}

	return nil
}

func (s *KafkaServer) Close() error {
	for _, closeFunc := range s.closerFuncs {
		err := closeFunc()
		if err != nil {
			logrus.WithError(err).Errorf("close http server failed")
		}
	}

	return nil
}
