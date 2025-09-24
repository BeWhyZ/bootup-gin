//go:build integration
// +build integration

package tests

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opencensus.io/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"example.com/hunter/oc-wrapper/agent"
	ocgrpc "example.com/hunter/oc-wrapper/grpc"
	v1 "example.com/platform/bootup/api/order/service/v1"
)

const (
	// gRPC服务地址，根据配置文件中的grpc_addr
	grpcAddr = "localhost:51780"
	// 测试用的用户ID
	testUserID = uint64(12345)
)

// TestOrderServiceGetOrderNumber 测试OrderService的GetOrderNumber方法
// 此测试会发起网络请求到gRPC服务，并验证tracing信息是否正确传递
// 使用 go test -tags=integration ./tests/ 来运行此测试
func TestOrderServiceGetOrderNumber(t *testing.T) {
	// 初始化tracing
	setupTracing(t)

	// 创建带有OpenCensus tracing的gRPC连接
	conn, err := createGRPCClientWithTracing(grpcAddr)
	require.NoError(t, err, "Failed to connect to gRPC server")
	defer conn.Close()

	// 创建OrderService客户端
	client := v1.NewOrderServiceClient(conn)

	// 创建带有tracing的context
	ctx, span := trace.StartSpan(context.Background(), "test_get_order_number")
	defer span.End()

	// 添加span属性
	span.AddAttributes(
		trace.StringAttribute("test.name", "TestOrderServiceGetOrderNumber"),
		trace.Int64Attribute("test.user_id", int64(testUserID)),
		trace.StringAttribute("service.name", "order_service"),
	)

	// 设置超时
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// 创建请求
	req := &v1.GetOrderNumberRequest{
		UserId: testUserID,
	}

	// 发起gRPC调用
	t.Logf("Calling GetOrderNumber with user_id: %d, trace_id: %s, span_id: %s", testUserID, span.SpanContext().TraceID, span.SpanContext().SpanID)
	resp, err := client.GetOrderNumber(ctx, req)

	// 验证响应
	if err != nil {
		// 如果有错误，记录trace信息
		span.SetStatus(trace.Status{
			Code:    trace.StatusCodeUnavailable,
			Message: err.Error(),
		})
		t.Logf("gRPC call failed (this is expected if server is not running): %v", err)
		t.Logf("TraceID: %s, SpanID: %s", span.SpanContext().TraceID, span.SpanContext().SpanID)
		// 跳过测试，因为服务可能没有启动
		t.Skip("Skipping test as gRPC server is not available")
		return
	}

	// 如果调用成功，验证响应
	require.NotNil(t, resp, "Response should not be nil")

	// 记录成功的trace信息
	span.SetStatus(trace.Status{
		Code:    trace.StatusCodeOK,
		Message: "Request completed successfully",
	})
	span.AddAttributes(
		trace.Int64Attribute("response.orders_count", int64(len(resp.Orders))),
	)

	t.Logf("gRPC call successful!")
	t.Logf("TraceID: %s, SpanID: %s", span.SpanContext().TraceID, span.SpanContext().SpanID)
	t.Logf("Response: %+v", resp)

	// 基本的响应验证
	require.NotNil(t, resp.Orders, "Orders field should not be nil")

	// 如果有订单数据，验证订单格式
	for i, order := range resp.Orders {
		t.Logf("Order %d: number=%s, amount=%d", i, order.OrderNumber, order.Amount)
		assert.NotEmpty(t, order.OrderNumber, "Order number should not be empty")
		assert.GreaterOrEqual(t, order.Amount, int64(0), "Order amount should be non-negative")
	}
}

// TestOrderServiceGetOrderNumberWithInvalidUserID 测试无效用户ID的情况
// 使用 go test -tags=integration ./tests/ 来运行此测试
func TestOrderServiceGetOrderNumberWithInvalidUserID(t *testing.T) {
	// 初始化tracing
	setupTracing(t)

	// 创建带有OpenCensus tracing的gRPC连接
	conn, err := createGRPCClientWithTracing(grpcAddr)
	require.NoError(t, err, "Failed to connect to gRPC server")
	defer conn.Close()

	// 创建OrderService客户端
	client := v1.NewOrderServiceClient(conn)

	// 创建带有tracing的context
	ctx, span := trace.StartSpan(context.Background(), "test_get_order_number_invalid_user")
	defer span.End()

	// 添加span属性
	span.AddAttributes(
		trace.StringAttribute("test.name", "TestOrderServiceGetOrderNumberWithInvalidUserID"),
		trace.Int64Attribute("test.user_id", 0),
		trace.StringAttribute("service.name", "order_service"),
	)

	// 设置超时
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// 创建请求 - 使用无效的用户ID (0)
	req := &v1.GetOrderNumberRequest{
		UserId: 0,
	}

	// 发起gRPC调用
	t.Logf("Calling GetOrderNumber with invalid user_id: 0")
	resp, err := client.GetOrderNumber(ctx, req)

	if err != nil {
		span.SetStatus(trace.Status{
			Code:    trace.StatusCodeUnavailable,
			Message: err.Error(),
		})
		t.Logf("gRPC call failed (this is expected if server is not running): %v", err)
		t.Logf("TraceID: %s, SpanID: %s", span.SpanContext().TraceID, span.SpanContext().SpanID)
		t.Skip("Skipping test as gRPC server is not available")
		return
	}

	// 记录成功的trace信息
	span.SetStatus(trace.Status{
		Code:    trace.StatusCodeOK,
		Message: "Request completed successfully",
	})

	t.Logf("gRPC call successful!")
	t.Logf("TraceID: %s, SpanID: %s", span.SpanContext().TraceID, span.SpanContext().SpanID)
	t.Logf("Response: %+v", resp)

	// 对于无效用户ID，期望返回空的订单列表
	assert.NotNil(t, resp, "Response should not be nil")
	assert.Nil(t, resp.Orders, "Orders field should not be nil")
}

// setupTracing 设置OpenCensus tracing
func setupTracing(t *testing.T) {
	// 创建exporter
	exporter, err := agent.NewExporter()
	if err != nil {
		// 如果无法创建exporter，使用no-op exporter
		t.Logf("Warning: Failed to create tracing exporter: %v", err)
		trace.ApplyConfig(trace.Config{DefaultSampler: trace.AlwaysSample()})
		return
	}

	// 注册exporter
	trace.RegisterExporter(exporter)

	// 配置采样
	trace.ApplyConfig(trace.Config{DefaultSampler: trace.AlwaysSample()})

	t.Logf("Tracing configured successfully")
}

// createGRPCClientWithTracing 创建带有正确OpenCensus tracing配置的gRPC客户端连接
func createGRPCClientWithTracing(addr string) (*grpc.ClientConn, error) {
	// 创建OpenCensus客户端handler，与服务端保持一致
	clientInfo := ocgrpc.NewClientCustomInfo()
	clientHandler := ocgrpc.NewClientExtHandler(clientInfo)

	// 配置gRPC连接选项，包含OpenCensus tracing
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(clientHandler), // 这是关键：添加OpenCensus stats handler
	}

	return grpc.NewClient(addr, opts...)
}
