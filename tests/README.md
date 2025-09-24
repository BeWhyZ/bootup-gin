# gRPC集成测试说明

本目录包含对OrderService的gRPC服务调用集成测试，包含完整的OpenCensus tracing信息。

## 测试内容

- `grpc_order_integration_test.go`: 集成测试，需要build tag `integration`
- `basic_test.go`: 基础单元测试，默认运行

### 集成测试功能（需要build tag）
1. **TestOrderServiceGetOrderNumber**: 测试正常的GetOrderNumber调用，包含完整tracing
2. **TestOrderServiceGetOrderNumberWithInvalidUserID**: 测试无效用户ID的情况

## 运行前准备

1. 确保gRPC服务已启动并运行在端口51780
2. 确保MySQL、Redis等依赖服务正常运行

## 运行测试

这些集成测试默认会被跳过，需要特定条件才会运行：

### 方法1: 使用build tag（推荐）
```bash
# 进入项目根目录
cd bootup

# 运行集成测试
go test -tags=integration ./tests/ -v

# 运行特定的集成测试
go test -tags=integration ./tests/ -run TestOrderServiceGetOrderNumber -v
```

### 方法2: 使用环境变量
```bash
# 设置环境变量运行集成测试
INTEGRATION_TEST=1 go test ./tests/ -v

# 或者先导出环境变量
export INTEGRATION_TEST=1
go test ./tests/ -v
```

### 默认行为（跳过集成测试）
```bash
# 默认运行会跳过所有集成测试
go test ./tests/ -v

# 使用短测试模式也会跳过集成测试
go test -short ./tests/ -v
```

## 测试特性

### Tracing支持
- 使用OpenCensus进行分布式追踪
- 客户端和服务端使用相同的OpenCensus配置，确保TraceID一致
- 每个测试都会生成TraceID和SpanID
- 包含测试相关的span属性（用户ID、服务名等）
- 记录请求状态和响应信息
- **重要**: 客户端使用`ocgrpc.NewClientExtHandler`确保与服务端tracing兼容

### 网络调用
- 真实的gRPC网络调用到localhost:51780
- 包含连接超时和请求超时处理
- 优雅处理服务不可用的情况

### 错误处理
- 当gRPC服务不可用时，测试会跳过而不是失败
- 包含详细的错误日志和trace信息
- 友好的提示信息指导用户启动服务

## 注意事项

1. 测试假设gRPC服务运行在localhost:51780
2. 如果服务未启动，测试会跳过而不是失败
3. 测试包含tracing信息，需要确保tracing配置正确
4. 建议在运行测试前启动完整的服务栈
