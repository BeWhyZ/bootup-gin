package tracex

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 测试辅助函数
func setupTestLogger() (*bytes.Buffer, func()) {
	buf := &bytes.Buffer{}
	originalOutput := logrus.StandardLogger().Out
	originalLevel := logrus.GetLevel()
	originalFormatter := logrus.StandardLogger().Formatter

	logrus.SetOutput(buf)
	logrus.SetLevel(logrus.DebugLevel)
	logrus.SetFormatter(&logrus.JSONFormatter{})

	return buf, func() {
		logrus.SetOutput(originalOutput)
		logrus.SetLevel(originalLevel)
		logrus.SetFormatter(originalFormatter)
	}
}

func parseLogOutput(t *testing.T, buf *bytes.Buffer) map[string]interface{} {
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) == 0 || lines[0] == "" {
		return nil
	}

	var result map[string]interface{}
	err := json.Unmarshal([]byte(lines[len(lines)-1]), &result)
	require.NoError(t, err)
	return result
}

// 测试基础功能
func TestNewLogger(t *testing.T) {
	logger := NewLogger()

	assert.NotNil(t, logger)
	assert.IsType(t, &tracex{}, logger)

	// 确保初始状态正确
	tracexImpl := logger.(*tracex)
	assert.NotNil(t, tracexImpl.ctx)
	assert.NotNil(t, tracexImpl.logFields.fields)
	assert.Nil(t, tracexImpl.logFields.err)
}

func TestExtract(t *testing.T) {
	ctx := context.Background()
	logger := Extract(ctx)

	assert.NotNil(t, logger)
	tracexImpl := logger.(*tracex)
	assert.Equal(t, ctx, tracexImpl.ctx)
}

// 测试字段操作的不可变性
func TestImmutability(t *testing.T) {
	logger := NewLogger()

	// 测试 WithField 不可变性
	logger1 := logger.WithField("key1", "value1")
	logger2 := logger.WithField("key2", "value2")

	// 原 logger 不应该受影响
	assert.NotEqual(t, logger, logger1)
	assert.NotEqual(t, logger, logger2)
	assert.NotEqual(t, logger1, logger2)

	// 测试内部状态独立性
	impl := logger.(*tracex)
	impl1 := logger1.(*tracex)
	impl2 := logger2.(*tracex)

	assert.Empty(t, impl.logFields.fields)
	assert.Equal(t, "value1", impl1.logFields.fields["key1"])
	assert.NotContains(t, impl1.logFields.fields, "key2")
	assert.Equal(t, "value2", impl2.logFields.fields["key2"])
	assert.NotContains(t, impl2.logFields.fields, "key1")
}

func TestWithField(t *testing.T) {
	buf, restore := setupTestLogger()
	defer restore()

	logger := NewLogger()
	logger.WithField("test_key", "test_value").Info("test message")

	result := parseLogOutput(t, buf)
	require.NotNil(t, result)

	assert.Equal(t, "test message", result["msg"])
	assert.Equal(t, "test_value", result["test_key"])
	assert.Equal(t, "info", result["level"])
	assert.Contains(t, result, "function")
	assert.Contains(t, result, "caller")
}

func TestWithFields(t *testing.T) {
	buf, restore := setupTestLogger()
	defer restore()

	logger := NewLogger()
	fields := logrus.Fields{
		"key1": "value1",
		"key2": 123,
		"key3": true,
	}

	logger.WithFields(fields).Info("test message")

	result := parseLogOutput(t, buf)
	require.NotNil(t, result)

	assert.Equal(t, "test message", result["msg"])
	assert.Equal(t, "value1", result["key1"])
	assert.Equal(t, float64(123), result["key2"]) // JSON 解析后数字变为 float64
	assert.Equal(t, true, result["key3"])
}

func TestWithJson(t *testing.T) {
	buf, restore := setupTestLogger()
	defer restore()

	logger := NewLogger()
	data := map[string]interface{}{
		"nested": "value",
		"number": 42,
	}

	logger.WithJson("json_field", data).Info("test message")

	result := parseLogOutput(t, buf)
	require.NotNil(t, result)

	assert.Contains(t, result, "json_field")
	jsonStr := result["json_field"].(string)

	var parsed map[string]interface{}
	err := json.Unmarshal([]byte(jsonStr), &parsed)
	assert.NoError(t, err)
	assert.Equal(t, "value", parsed["nested"])
	assert.Equal(t, float64(42), parsed["number"])
}

func TestWithContext(t *testing.T) {
	buf, restore := setupTestLogger()
	defer restore()

	logger := NewLogger()
	ctx := context.WithValue(context.Background(), "test", "context_value")

	// WithContext 应该返回新实例
	ctxLogger := logger.WithContext(ctx)
	assert.NotEqual(t, logger, ctxLogger)

	ctxLogger.Info("test message")

	result := parseLogOutput(t, buf)
	require.NotNil(t, result)

	// 验证 function 字段更新了调用者信息
	assert.Contains(t, result, "function")
	function := result["function"].(string)
	assert.Contains(t, function, "TestWithContext")
}

// 测试错误处理
func TestErrorHandling(t *testing.T) {
	buf, restore := setupTestLogger()
	defer restore()

	logger := NewLogger()
	testErr := errors.New("test error")

	// 测试 SetErr
	errLogger := logger.SetErr(testErr)
	assert.Equal(t, testErr, errLogger.Err())
	assert.Nil(t, logger.Err()) // 原 logger 不受影响

	// 测试 WithError
	errLogger2 := logger.WithError(testErr)
	assert.Equal(t, testErr, errLogger2.Err())

	errLogger2.Error("error message")

	result := parseLogOutput(t, buf)
	require.NotNil(t, result)

	assert.Equal(t, "error message", result["msg"])
	assert.Equal(t, "error", result["level"])
	assert.Equal(t, "test error", result["error"])
}

func TestWrapError(t *testing.T) {
	logger := NewLogger()
	originalErr := errors.New("original error")

	// 测试 Wrap
	wrappedLogger := logger.Wrap(originalErr, "wrapped")
	err := wrappedLogger.Err()
	assert.Contains(t, err.Error(), "wrapped")
	assert.Contains(t, err.Error(), "original error")

	// 测试 Wrapf
	wrappedLogger2 := logger.Wrapf(originalErr, "wrapped with %s", "format")
	err2 := wrappedLogger2.Err()
	assert.Contains(t, err2.Error(), "wrapped with format")
	assert.Contains(t, err2.Error(), "original error")
}

func TestWithMessage(t *testing.T) {
	logger := NewLogger()
	originalErr := errors.New("original error")

	// 测试 WithMessage
	msgLogger := logger.WithMessage(originalErr, "additional message")
	err := msgLogger.Err()
	assert.Contains(t, err.Error(), "additional message")
	assert.Contains(t, err.Error(), "original error")

	// 测试 WithMessagef
	msgLogger2 := logger.WithMessagef(originalErr, "message with %d", 123)
	err2 := msgLogger2.Err()
	assert.Contains(t, err2.Error(), "message with 123")
	assert.Contains(t, err2.Error(), "original error")
}

// 测试所有日志级别
func TestLogLevels(t *testing.T) {
	buf, restore := setupTestLogger()
	defer restore()

	logger := NewLogger()

	testCases := []struct {
		name     string
		logFunc  func()
		expected string
	}{
		{"Debug", func() { logger.Debug("debug message") }, "debug"},
		{"Info", func() { logger.Info("info message") }, "info"},
		{"Warn", func() { logger.Warn("warn message") }, "warning"},
		{"Warning", func() { logger.Warning("warning message") }, "warning"},
		{"Error", func() { logger.Error("error message") }, "error"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			buf.Reset()
			tc.logFunc()

			result := parseLogOutput(t, buf)
			require.NotNil(t, result)
			assert.Equal(t, tc.expected, result["level"])
		})
	}
}

func TestFormattedLogging(t *testing.T) {
	buf, restore := setupTestLogger()
	defer restore()

	logger := NewLogger()

	testCases := []struct {
		name     string
		logFunc  func()
		expected string
	}{
		{"Debugf", func() { logger.Debugf("debug %s", "formatted") }, "debug formatted"},
		{"Infof", func() { logger.Infof("info %d", 123) }, "info 123"},
		{"Warnf", func() { logger.Warnf("warn %v", true) }, "warn true"},
		{"Errorf", func() { logger.Errorf("error %s %d", "test", 456) }, "error test 456"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			buf.Reset()
			tc.logFunc()

			result := parseLogOutput(t, buf)
			require.NotNil(t, result)
			assert.Equal(t, tc.expected, result["msg"])
		})
	}
}

// 测试并发安全性
func TestConcurrentSafety(t *testing.T) {
	logrus.SetOutput(io.Discard) // 禁用输出以专注测试并发
	defer logrus.SetOutput(logrus.StandardLogger().Out)

	logger := NewLogger()

	const numGoroutines = 100
	const numOperations = 1000

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	// 启动多个 goroutine 同时操作
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()

			for j := 0; j < numOperations; j++ {
				// 测试字段操作的并发安全
				l1 := logger.WithField("goroutine_id", id)
				l2 := l1.WithField("operation_id", j)
				l3 := l2.WithField("timestamp", time.Now().Unix())

				// 测试错误处理的并发安全
				if j%10 == 0 {
					l3 = l3.WithError(fmt.Errorf("test error %d", j))
				}

				// 测试上下文的并发安全
				ctx := context.WithValue(context.Background(), "test", id)
				l4 := l3.WithContext(ctx)

				// 实际日志输出
				l4.Info("concurrent test")
			}
		}(i)
	}

	wg.Wait()
	// 如果没有 panic，说明并发安全
}

// 测试字段复制的正确性
func TestFieldCopyCorrectness(t *testing.T) {
	logger := NewLogger()

	// 创建一个带有字段的 logger
	logger1 := logger.WithField("shared", "value")

	// 从 logger1 派生两个不同的 logger
	logger2 := logger1.WithField("unique2", "value2")
	logger3 := logger1.WithField("unique3", "value3")

	// 验证字段隔离
	impl1 := logger1.(*tracex)
	impl2 := logger2.(*tracex)
	impl3 := logger3.(*tracex)

	assert.Equal(t, 1, len(impl1.logFields.fields))
	assert.Equal(t, "value", impl1.logFields.fields["shared"])

	assert.Equal(t, 2, len(impl2.logFields.fields))
	assert.Equal(t, "value", impl2.logFields.fields["shared"])
	assert.Equal(t, "value2", impl2.logFields.fields["unique2"])
	assert.NotContains(t, impl2.logFields.fields, "unique3")

	assert.Equal(t, 2, len(impl3.logFields.fields))
	assert.Equal(t, "value", impl3.logFields.fields["shared"])
	assert.Equal(t, "value3", impl3.logFields.fields["unique3"])
	assert.NotContains(t, impl3.logFields.fields, "unique2")
}

// 测试 caller 信息的正确性
func TestCallerInformation(t *testing.T) {
	buf, restore := setupTestLogger()
	defer restore()

	logger := NewLogger()

	// 这个函数调用应该被记录为 caller
	logger.Info("test caller")

	result := parseLogOutput(t, buf)
	require.NotNil(t, result)

	// 验证 function 字段
	function := result["function"].(string)
	assert.Contains(t, function, "TestCallerInformation")

	// 验证 caller 字段（文件:行号）
	caller := result["caller"].(string)
	assert.Contains(t, caller, "tracex_test.go")
	assert.Contains(t, caller, ":")
}

// 测试链式调用
func TestChainedCalls(t *testing.T) {
	buf, restore := setupTestLogger()
	defer restore()

	logger := NewLogger()
	ctx := context.Background()

	// 测试复杂的链式调用
	logger.WithContext(ctx).
		WithField("step", "1").
		WithField("data", "test").
		WithField("timestamp", time.Now().Unix()).
		Info("chained call test")

	result := parseLogOutput(t, buf)
	require.NotNil(t, result)

	assert.Equal(t, "chained call test", result["msg"])
	assert.Equal(t, "1", result["step"])
	assert.Equal(t, "test", result["data"])
	assert.Contains(t, result, "timestamp")
}

// 测试 Report 功能
func TestReport(t *testing.T) {
	logger := NewLogger()
	testErr := errors.New("test error for reporting")

	errLogger := logger.SetErr(testErr).WithField("context", "test")

	// Report 应该不会 panic
	assert.NotPanics(t, func() {
		errLogger.Report()
	})
}

// 基准测试
func BenchmarkWithField(b *testing.B) {
	logrus.SetOutput(io.Discard)
	logger := NewLogger()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.WithField("key", i).Info("benchmark")
	}
}

func BenchmarkChainedFields(b *testing.B) {
	logrus.SetOutput(io.Discard)
	logger := NewLogger()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.WithContext(ctx).
			WithField("key1", i).
			WithField("key2", "value").
			WithField("key3", time.Now().Unix()).
			Info("benchmark")
	}
}

func BenchmarkConcurrent(b *testing.B) {
	logrus.SetOutput(io.Discard)
	logger := NewLogger()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			logger.WithField("goroutine", "test").Info("concurrent benchmark")
		}
	})
}
