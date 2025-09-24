package util

import (
	"context"
	"testing"

	"github.com/grpc-ecosystem/go-grpc-middleware/logging/logrus/ctxlogrus"
	ctxtags "github.com/grpc-ecosystem/go-grpc-middleware/tags"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.opencensus.io/trace"
)

func TestMakeNewContextFromOldOneWithoutTracing(t *testing.T) {
	// 创建一个没有 tracing 信息的 context
	ctx := context.Background()

	// 设置自定义 logger
	customLogger := logrus.New()
	customLogger.SetLevel(logrus.InfoLevel)
	customLogger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	logger := customLogger.WithFields(logrus.Fields{
		"service": "test-service",
		"version": "1.0.0",
	})
	ctx = ctxlogrus.ToContext(ctx, logger)

	// 调用 MakeNewContextFromOldOne
	newCtx := MakeNewContextFromOldOne(ctx)

	// 验证其他信息是否正确复制
	tags := ctxtags.Extract(newCtx)
	require.NotNil(t, tags, "Tags should be present in new context")

	// 验证 logrus 信息是否正确复制
	newLogger := ctxlogrus.Extract(newCtx)
	require.NotNil(t, newLogger, "Logger should be present in new context")

	// 验证自定义字段是否正确继承
	require.Equal(t, "test-service", newLogger.Data["service"], "Custom service field should be inherited")
	require.Equal(t, "1.0.0", newLogger.Data["version"], "Custom version field should be inherited")

	// 验证日志级别是否正确继承
	require.Equal(t, logrus.InfoLevel, newLogger.Logger.GetLevel(), "Log level should be inherited")

	// 验证日志格式是否正确继承
	_, ok := newLogger.Logger.Formatter.(*logrus.TextFormatter)
	require.True(t, ok, "Log formatter should be inherited")

	// 验证日志输出
	newLogger.Info("Test log message")
}

func TestMakeNewContextFromOldOne(t *testing.T) {
	t.Run("with existing tracing", func(t *testing.T) {
		// 创建一个有 tracing 信息的 context
		ctx := context.Background()
		ctx = MakeTrace(ctx)

		// 设置自定义 logger
		customLogger := logrus.New()
		customLogger.SetLevel(logrus.DebugLevel)
		customLogger.SetFormatter(&logrus.JSONFormatter{})
		logger := customLogger.WithFields(logrus.Fields{
			"environment": "test",
			"component":   "tracing-test",
		})
		ctx = ctxlogrus.ToContext(ctx, logger)

		originalSpan := trace.FromContext(ctx)
		originalTraceID := originalSpan.SpanContext().TraceID
		originalSpanID := originalSpan.SpanContext().SpanID

		// 调用 MakeNewContextFromOldOne
		newCtx := MakeNewContextFromOldOne(ctx)
		newSpan := trace.FromContext(newCtx)

		// 验证 tracing 信息
		require.NotNil(t, newSpan, "New context should have tracing information")
		require.Equal(t, originalTraceID.String(), newSpan.SpanContext().TraceID.String(),
			"TraceID should be inherited from parent span")
		require.NotEqual(t, originalSpanID.String(), newSpan.SpanContext().SpanID.String(),
			"SpanID should be different as it's a new span")

		// 验证 tags
		tags := ctxtags.Extract(newCtx)
		require.NotNil(t, tags, "Tags should be present in new context")

		// 验证 logrus
		newLogger := ctxlogrus.Extract(newCtx)
		require.NotNil(t, newLogger, "Logger should be present in new context")

		// 验证自定义字段是否正确继承
		require.Equal(t, "test", newLogger.Data["environment"], "Custom environment field should be inherited")
		require.Equal(t, "tracing-test", newLogger.Data["component"], "Custom component field should be inherited")

		// 验证日志级别是否正确继承
		require.Equal(t, logrus.DebugLevel, newLogger.Logger.GetLevel(), "Log level should be inherited")

		// 验证日志格式是否正确继承
		_, ok := newLogger.Logger.Formatter.(*logrus.JSONFormatter)
		require.True(t, ok, "Log formatter should be inherited")

		// 验证日志输出
		newLogger.Debug("Test debug message with tracing")
	})

	t.Run("without tracing", func(t *testing.T) {
		// 创建一个没有 tracing 信息的 context
		ctx := context.Background()

		// 调用 MakeNewContextFromOldOne
		newCtx := MakeNewContextFromOldOne(ctx)
		newSpan := trace.FromContext(newCtx)

		// 验证 tracing 信息
		require.NotNil(t, newSpan, "New context should have new tracing information")
		require.NotEmpty(t, newSpan.SpanContext().TraceID.String(),
			"New context should have a valid TraceID")
		require.NotEmpty(t, newSpan.SpanContext().SpanID.String(),
			"New context should have a valid SpanID")

		// 验证 logrus
		logger := ctxlogrus.Extract(newCtx)
		require.NotNil(t, logger, "Logger should be present in new context")
	})

	t.Run("with nil context", func(t *testing.T) {
		// 使用 nil context
		newCtx := MakeNewContextFromOldOne(nil)
		newSpan := trace.FromContext(newCtx)

		// 验证 tracing 信息
		require.NotNil(t, newSpan, "New context should have new tracing information")
		require.NotEmpty(t, newSpan.SpanContext().TraceID.String(),
			"New context should have a valid TraceID")
		require.NotEmpty(t, newSpan.SpanContext().SpanID.String(),
			"New context should have a valid SpanID")

		// 验证 logrus
		logger := ctxlogrus.Extract(newCtx)
		require.NotNil(t, logger, "Logger should be present in new context")
	})

}
