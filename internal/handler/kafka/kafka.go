package kafka

import (
	"context"

	"github.com/google/wire"

	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/internal/service"

	"github.com/IBM/sarama"
)

var Provider = wire.NewSet(NewKafkaConsumerManager)

type KafkaConsumerManagers interface {
	PayToLMSHandler(ctx context.Context, msg *sarama.ConsumerMessage) error
}

type ConsumerProcessorImpl struct {
	bootupSvc *service.BootupImpl
	config    *conf.Config
}

func NewKafkaConsumerManager(config *conf.Config, bootupSvc *service.BootupImpl) KafkaConsumerManagers {
	return &ConsumerProcessorImpl{
		config:    config,
		bootupSvc: bootupSvc,
	}
}

func (c *ConsumerProcessorImpl) PayToLMSHandler(ctx context.Context, msg *sarama.ConsumerMessage) error {
	return nil
}
