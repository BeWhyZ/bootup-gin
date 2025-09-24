package kafka

import (
	"context"
	"path"
	"reflect"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"

	tracetag "example.com/cc/pkg/trace"
	checker "example.com/glory/resource-checker"

	"github.com/IBM/sarama"
	"github.com/getsentry/sentry-go"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"go.opencensus.io/trace"
)

type MessageConsumer func(context.Context, *sarama.ConsumerMessage) error

type ConsumerManager struct {
	client              sarama.Client
	consumer            sarama.Consumer
	offsetManager       sarama.OffsetManager
	poms                []sarama.PartitionOffsetManager
	messageConsumer     MessageConsumer
	messageConsumerName string
	consumerGroup       string
	topic               string
	quit                chan struct{}
}

func NewConsumerManager(brokers []string, version, topic, consumerGroup string, sasl bool, username, password string, messageConsumer MessageConsumer) (*ConsumerManager, error) {
	logrus.Infof("init kafka Consumer:%v %v %v", brokers, topic, consumerGroup)
	ver, err := sarama.ParseKafkaVersion(version)
	if err != nil {
		return nil, errors.Wrapf(err, "sarama.ParseKafkaVersion(%s)", version)
	}

	kafkaConfig := sarama.NewConfig()
	kafkaConfig.Version = ver
	kafkaConfig.Consumer.Offsets.Initial = sarama.OffsetOldest

	kafkaConfig.Net.SASL.Enable = sasl
	if sasl {
		kafkaConfig.Net.SASL.Mechanism = sarama.SASLTypePlaintext
		kafkaConfig.Net.SASL.User = username
		kafkaConfig.Net.SASL.Password = password
	}
	kafkaClient, err := sarama.NewClient(brokers, kafkaConfig)
	if err != nil {
		return nil, err
	}

	kafkaConsumer, err := sarama.NewConsumerFromClient(kafkaClient)
	if err != nil {
		return nil, err
	}

	kafkaOffsetManager, err := sarama.NewOffsetManagerFromClient(consumerGroup, kafkaClient)
	if err != nil {
		return nil, err
	}

	// Parse consumer name
	fullName := runtime.FuncForPC(reflect.ValueOf(messageConsumer).Pointer()).Name()
	messageConsumerName := path.Base(fullName)

	// Register resource checker
	segs := strings.Split(fullName, ".")
	shortName := segs[len(segs)-1]
	if sasl {
		checker.Register(checker.NewKafkaCheckerWithSASL(
			brokers, topic, consumerGroup, shortName,
			true, username, password,
		))
	} else {
		checker.Register(checker.NewKafkaChecker(
			brokers, topic, consumerGroup, shortName,
			true,
		))
	}
	return &ConsumerManager{
		client:              kafkaClient,
		consumer:            kafkaConsumer,
		offsetManager:       kafkaOffsetManager,
		messageConsumer:     messageConsumer,
		messageConsumerName: messageConsumerName,
		consumerGroup:       consumerGroup,
		topic:               topic,
		quit:                make(chan struct{}),
	}, nil
}

func (cm *ConsumerManager) Run(ctx context.Context) error {
	logrus.Infof("start to run %v", *cm)
	defer func() {
		logrus.Infof("consumerGroup: %s, topic: %s, exit", cm.consumerGroup, cm.topic)
	}()

	wg := sync.WaitGroup{}

	partitions, err := cm.consumer.Partitions(cm.topic)
	if err != nil {
		return err
	}

	poms := make([]sarama.PartitionOffsetManager, len(partitions))
	for i, partition := range partitions {

		pom, err := cm.offsetManager.ManagePartition(cm.topic, partition)
		if err != nil {
			return err
		}

		poms[i] = pom
		wg.Add(1)
		go func(partition int32, pom sarama.PartitionOffsetManager) {
			cm.consumePartition(ctx, pom, partition)
			wg.Done()
		}(partition, pom)
	}

	wg.Wait()

	return nil
}

func (cm *ConsumerManager) consumePartition(ctx context.Context, pom sarama.PartitionOffsetManager, partition int32) {
	logrus.Infof("start to consume %v consume %d", *cm, partition)
	if rval := recover(); rval != nil {
		debug.PrintStack()
		logrus.Error(rval)
	}
	offset, metadata := pom.NextOffset()
	pc, err := cm.consumer.ConsumePartition(cm.topic, partition, offset)
	if err != nil {
		if err == sarama.ErrOffsetOutOfRange {
			offset = sarama.OffsetNewest
			pc, err = cm.consumer.ConsumePartition(cm.topic, partition, offset)

		}

		if err != nil {
			reportErr(err)
			logrus.Fatal(err)
		}
	}

	defer pc.Close()
	hub := sentry.CurrentHub().Clone()
	hub.ConfigureScope(func(scope *sentry.Scope) {
		scope.SetTags(map[string]string{
			"topic":     cm.topic,
			"partition": strconv.FormatInt(int64(partition), 10),
			"offset":    strconv.FormatInt(offset, 10),
		})
	})

	for {
		select {
		case err := <-pc.Errors():
			if err != nil {
				reportErr(err)
			}
		case msg := <-pc.Messages():
			if msg != nil {
				func() {
					ctx, span := startSpan(ctx, cm)
					defer span.End()

					defer func() {
						if err := recover(); err != nil {
							debug.PrintStack()

							sc := span.SpanContext()
							hub.WithScope(func(scope *sentry.Scope) {
								scope.SetTags(map[string]string{
									tracetag.TagTraceId: sc.TraceID.String(),
									tracetag.TagSpanId:  sc.SpanID.String(),
								})
							})
							hub.Recover(err)
						}
					}()

					err := cm.messageConsumer(ctx, msg)
					if err != nil {
						span.AddAttributes(
							trace.BoolAttribute(TRACING_ERROR_TAG, true),
							trace.StringAttribute(TRACING_ERROR_MESSAGE_TAG, err.Error()),
						)
						reportErr(err)
					} else {
						logrus.Infof("partition %d consume %v offset %d", partition, string(msg.Value), msg.Offset)
						pom.MarkOffset(msg.Offset+1, metadata)
					}
				}()
			}
		case <-cm.quit:
			return
		}
	}
}

func (cm *ConsumerManager) Close() error {

	close(cm.quit)

	if len(cm.poms) != 0 {
		for _, poms := range cm.poms {
			poms.Close()
		}
	}

	if cm.offsetManager != nil {
		cm.offsetManager.Close()
	}

	if cm.consumer != nil {
		cm.consumer.Close()
	}

	if cm.client != nil {
		cm.client.Close()
	}

	return nil
}

func reportErr(err error) {
	logrus.Errorf("Kafka Consumer err: %+v", err)
}
