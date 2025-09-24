# Go微服务开发模板 (Bootup)

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)](Dockerfile)
[![Architecture](https://img.shields.io/badge/Architecture-Clean-brightgreen.svg)](README.md#architecture)

> 🚀 快速启动微服务开发的脚手架项目

## 项目简介

这是一个基于Go语言的**微服务开发模板项目**，旨在帮助开发者快速构建标准化的微服务应用。

### 🎯 项目目标
- **快速启动**：提供完整的微服务开发脚手架，减少项目初始化时间
- **标准化**：统一的项目结构和开发规范，提高团队协作效率
- **可扩展**：基于清洁架构设计，易于扩展和维护
- **生产就绪**：包含完整的监控、日志、配置管理等生产环境必需功能

### 💡 设计理念
本项目的架构设计参考了 [Kratos](https://github.com/go-kratos/kratos) 框架的思想，重点关注：
- **分层架构的隔离性**：清晰的职责分离和依赖管理
- **测试友好**：完整的单元测试和Mock支持
- **可观测性**：统一的日志、监控和链路追踪

### 🚦 快速开始
建议从以下两个方面开始了解项目：
1. **HTTP服务**：查看 `internal/handler/http/` 和 `internal/server/http.go`
2. **gRPC服务**：查看 `internal/handler/grpc/` 和 `internal/server/grpc.go`

### ⚠️ 注意事项
本项目包含一些可选的技术依赖，您可以根据实际需求进行调整：
- **日志系统**：当前使用 logrus，可升级为其他日志库
- **配置管理**：支持多种配置加载方式
- **链路追踪**：使用 OpenCensus，建议升级为 OpenTelemetry

---

## 🛠 技术栈

| 组件类型 | 技术选型 | 说明 |
|---------|----------|------|
| **Web框架** | [Gin](https://gin-gonic.com/) | 高性能HTTP Web框架 |
| **RPC框架** | [gRPC](https://grpc.io/) | 高性能、开源的通用RPC框架 |
| **ORM** | [GORM](https://gorm.io/) | Go语言ORM库，开发者友好 |
| **缓存** | [go-redis](https://github.com/redis/go-redis) | Redis客户端，支持连接池和集群 |
| **日志** | [Logrus](https://github.com/sirupsen/logrus) | 结构化日志库 |
| **链路追踪** | [OpenCensus](https://opencensus.io/) | 分布式追踪和监控 |
| **错误监控** | [Sentry](https://sentry.io/) | 实时错误监控和性能监控 |
| **任务队列** | [Asynq](https://github.com/hibiken/asynq) | Redis-based分布式任务队列 |
| **依赖注入** | [Wire](https://github.com/google/wire) | Google开源的编译时依赖注入 |
| **数据库迁移** | [Goose](https://github.com/pressly/goose) | 数据库迁移工具 |

## 🏗 架构设计

### 📋 核心特性

- ✅ **清洁架构**：四层分离，职责明确
- ✅ **依赖注入**：使用Wire实现编译时依赖注入
- ✅ **接口驱动**：面向接口编程，便于测试和扩展
- ✅ **多服务模式**：支持HTTP、gRPC、任务队列等多种服务
- ✅ **可观测性**：完整的日志、监控、链路追踪
- ✅ **容器化**：Docker支持，易于部署

### 🔄 分层架构

本项目采用**清洁架构**设计理念，从外到内分为四层：

```
┌─────────────────┐
│     Server      │ ← 服务启动和基础设施
├─────────────────┤
│     Handler     │ ← API接口处理和参数校验  
├─────────────────┤
│     Service     │ ← 核心业务逻辑处理
├─────────────────┤
│      Data       │ ← 数据存储和外部调用
└─────────────────┘
```

#### 1. Server 层
- **职责**：服务启动和基础设施初始化
- **作用**：负责HTTP/gRPC/Kafka等服务器的启动配置，中间件配置，路由注册等
- **位置**：`internal/server/`

#### 2. Handler 层
- **职责**：API接口的参数校验和数据返回
- **作用**：处理HTTP请求/响应，参数验证，错误处理，数据格式转换
- **位置**：`internal/handler/`
- **特点**：轻量级，只负责接口层面的处理，业务逻辑委托给Service层

#### 3. Service 层
- **职责**：核心业务逻辑处理
- **作用**：实现具体的业务逻辑，通过Repo接口与数据层交互
- **位置**：`internal/service/`
- **特点**：
  - 定义Repo抽象接口，实现依赖倒置
  - 所有对外API接口对象均由Service层定义
  - 完全隔离强耦合性，通过接口与Data层解耦

#### 4. Data 层
- **职责**：数据存储和外部服务调用
- **作用**：实现Service层定义的Repo接口，处理数据库、缓存、外部API调用
- **位置**：`internal/data/`
- **特点**：实现Service层定义的抽象接口，提供具体的数据操作

### 🔌 依赖注入

使用Google Wire进行**编译时依赖注入**，具有以下优势：
- **编译时检查**：依赖关系在编译时验证，避免运行时错误
- **性能优异**：无反射，无运行时开销
- **类型安全**：完全的类型检查，IDE友好
- **可测试性**：便于Mock和单元测试

## 📁 项目结构

<details>
<summary>点击展开完整目录结构</summary>

```shell
.
├── Dockerfile                    # Docker构建文件
├── Makefile                      # 构建和开发工具脚本
├── README.md                     # 项目文档
├── bin/                          # 编译后的二进制文件目录
│   ├── asynq
│   ├── http
│   ├── job
│   └── kafka_consumer
├── cmd
│   ├── asynq # 异步任务 定时任务服务
│   │   ├── main.go
│   │   ├── wire.go # 这里的wire 原则上不需要改动只依赖 server层的Provider 和 NewOptions
│   │   └── wire_gen.go # 通过 make generate生成 同样可以通过 make wire-gen 生成
│   ├── grpc # grpc 服务
│   │   ├── main.go
│   │   ├── wire.go # 这里的wire 原则上不需要改动只依赖 server层的Provider 和 NewOptions
│   │   └── wire_gen.go # 通过 make generate生成 同样可以通过 make wire-gen 生成
│   ├── http # http 服务
│   │   ├── main.go
│   │   ├── wire.go # 这里的wire 原则上不需要改动只依赖 server层的Provider 和 NewOptions
│   │   └── wire_gen.go # 通过 make generate生成 同样可以通过 make wire-gen 生成
│   ├── job # job 数据修复、一次性任务等
│   │   ├── command.go
│   │   ├── main.go
│   │   ├── wire.go # 这里的wire 原则上不需要改动只依赖 server层的Provider 和 NewOptions
│   │   └── wire_gen.go # 通过 make generate生成 同样可以通过 make wire-gen 生成
│   ├── kafka_consumer # kafka消费服务
│   │   ├── main.go
│   │   ├── wire.go # 这里的wire 原则上不需要改动只依赖 server层的Provider 和 NewOptions
│   │   └── wire_gen.go # 通过 make generate生成 同样可以通过 make wire-gen 生成
│   └── util
│       └── util.go
├── conf # 配置信息(这部分内容需要优化一下,目前有点混乱)
│   ├── app.config.json
│   ├── conf.go
│   ├── config_list.go
│   ├── config_test.go
│   ├── cors.go
│   ├── dva_watch.go # 动态加载
│   ├── internal_users.config.json
│   ├── llm_prompts.json
│   ├── loader.go
│   ├── mode.go
│   ├── opt_dva.go
│   └── opt_local.go
├── internal # 核心业务代码，按照分层架构组织
│   ├── data # Data层：数据存储和外部服务调用的封装层
│   │   ├── account # 账号服务调用封装，外部服务调用示例
│   │   │   ├── account.go # 调用其他服务代码样例
│   │   │   ├── account_test.go # 调用其他服务测试样例
│   │   │   ├── mock   # make generate 会生成此文件夹下的文件 用于单元测试
│   │   │   │   ├── account.go
│   │   │   │   ├── auth_service.go
│   │   │   │   └── user_service.go
│   │   │   └── provider.go
│   │   ├── cache # Redis操作封装，使用go-redis v9
│   │   │   ├── cache.go # 缓存客户端封装
│   │   │   ├── dashboard.go # cache层编码样例
│   │   │   ├── dashboard_test.go # cache层测试样例
│   │   │   ├── mock
│   │   │   │   └── redis.go
│   │   │   ├── order.go # 订单缓存操作示例
│   │   │   ├── provider.go
│   │   │   ├── types
│   │   │   │   └── types.go
│   │   │   ├── wire.go # 此处的wire专门用户单元测试 修改之后需要执行 make generate 
│   │   │   └── wire_gen.go
│   │   ├── data.go # Data层基础设施(Infra)定义
│   │   ├── db # MySQL操作封装
│   │   │   ├── db.go
│   │   │   ├── mock
│   │   │   │   ├── db.go
│   │   │   │   └── mysql.go
│   │   │   └── wire.go # 此处的wire专门用户单元测试 修改之后需要执行 make generate 
│   │   ├── error.go # Data层错误处理
│   │   ├── order.go # 订单数据操作实现(实现service层定义的OrderRepo接口)
│   │   ├── order_test.go # 订单数据操作测试
│   │   ├── provider.go # Data层依赖注入配置
│   │   ├── wire.go
│   │   └── wire_gen.go
│   ├── handler # Handler层：API接口的参数校验和返回处理
│   │   ├── asynq # asynq server 对应的handler
│   │   │   ├── asynq.go
│   │   │   ├── cron # 定时任务的逻辑写这里
│   │   │   │   └── cron.go
│   │   │   └── task # 异步任务的逻辑写这里
│   │   │       └── task.go
│   │   ├── grpc # grpc 服务对应的handler
│   │   │   └── order.go
│   │   ├── http # http 服务对应的handler
│   │   │   ├── handler.go # HTTP handler基础结构
│   │   │   ├── order.go # 订单相关API handler
│   │   │   └── response.go # 统一响应处理
│   │   ├── job # job 服务对应的handler
│   │   │   └── job.go
│   │   └── kafka
│   │       └── kafka.go
│   ├── model # 数据模型定义
│   │   ├── gen # make migration 会自动生成这里的文件(不允许改动)
│   │   │   ├── goose_db_version.gen.go
│   │   │   └── orders.gen.go
│   │   ├── gorm_scanner.go
│   │   └── types.go # 用于重新定义gen下面的结构体,可以自定义方法和复杂字段
│   ├── server # Server层：服务启动和基础设施配置
│   │   ├── asynq.go
│   │   ├── grpc.go
│   │   ├── http.go
│   │   ├── job.go
│   │   ├── kafka.go
│   │   ├── middleware.go
│   │   ├── provider.go # Server层依赖注入配置
│   │   └── router.go
│   └── service # Service层：核心业务逻辑，定义Repo抽象接口
│       ├── mocks
│       │   └── repo.go # Service层接口的mock实现，用于单元测试
│       ├── order.go # 订单业务逻辑实现
│       ├── order_test.go # 订单业务逻辑测试
│       ├── provider.go # Service层依赖注入配置
│       ├── repo_interface.go # Repo抽象接口定义(关键：实现依赖倒置)
│       ├── service.go # Service接口定义和实现
│       ├── types.go # Service层数据类型定义
│       ├── wire.go # 此处的wire专门用户单元测试 修改之后需要执行 make generate 
│       └── wire_gen.go
├── deploy # 部署到k8s的脚本,根据实际情况修改resource.json
│   ├── deploy.sh
│   └── resource.json
├── docker-compose.yaml #用于本地启动 mysql redis 单元测试,以及本地调试时使用
├── env
│   ├── env.go
│   ├── global
│   │   └── global.go
│   └── trace_local.go
├── fixture # 单元测试数据文件存放目录
│   └── local_boot_data
│       └── db_dump.sql
├── go.mod
├── go.sum
├── lefthook.yml # githook配置，提交时会跑单元测试
├── migrations # migration文件, 通过DMS建标之后 可以通过show create table orders
│   ├── 20250401015022_create_table_orders.sql
│   └── migration.go
├── pkg # 项目通用的包
│   ├── closer
│   │   └── closer.go
│   ├── codes # 项目中的业务错误码都定义在这里
│   │   ├── business.go
│   │   └── task.go
│   ├── constantx
│   │   ├── const.go
│   │   └── task.go
│   ├── http
│   │   ├── client.go
│   │   ├── oc.go
│   │   ├── util.go
│   │   └── util_test.go
│   ├── kafka
│   │   ├── consumer.go
│   │   └── tracing.go
│   ├── middleware
│   │   └── auditlog
│   │       └── auditlog.go
│   ├── task
│   │   ├── mocks
│   │   │   └── task.go
│   │   ├── task.go
│   │   ├── type.go
│   │   └── types_test.go
│   └── tracex
│       └── tracex.go
├── proto
│   └── order.proto
├── script
│   ├── db.sh # 本地数据库相关操作的封装
│   ├── port-forward.sh # 转发开发环境或者线上环境的port到本地
│   └── waiting
│       └── mysql.go
└── util # 公共函数
    ├── context.go
    ├── context_test.go
    ├── ictx
    │   └── ictx.go
    ├── map.go
    ├── rpc_conn.go
    ├── slicex
    │   └── slicex.go
    └── time.go
```

</details>

## 🎯 设计原则

### 1. 依赖倒置原则（DIP）
- **Service层定义Repo接口**：在 `internal/service/repo_interface.go` 中定义所有数据操作的抽象接口
- **Data层实现接口**：在 `internal/data/` 中实现Service层定义的接口
- **好处**：Service层不依赖具体实现，便于单元测试和Mock

### 2. 单一职责原则（SRP）
- **Server层**：只负责服务启动和基础设施配置
- **Handler层**：只负责请求响应处理和参数校验
- **Service层**：只负责业务逻辑处理
- **Data层**：只负责数据存储和外部服务调用

### 3. 接口隔离原则（ISP）
- 每个Repo接口只包含相关的方法
- Handler只依赖需要的Service接口
- Service只依赖需要的Repo接口

### 4. 开闭原则（OCP）
- 通过接口扩展功能，无需修改现有代码
- 新增数据源只需实现对应的Repo接口
- 新增业务逻辑只需在Service层扩展

## 🚀 快速开始

### 📋 环境要求

- Go 1.24+
- MySQL 5.7+
- Redis 6.0+
- Docker & Docker Compose（可选）

### 🛠 本地开发

1. **克隆项目**
```bash
git clone <your-repo-url>
cd bootup-gin
```

2. **安装依赖工具**
```bash
make install-tools
```

3. **启动基础设施（MySQL + Redis）**
```bash
make local-data-init
```

## tools
```shell
go install gorm.io/gen/tools/gentool@latest
go install github.com/pressly/goose/v3/cmd/goose@latest
go install github.com/swaggo/swag/cmd/swag@latest
go install github.com/google/wire/cmd/wire@latest
go install github.com/evilmartians/lefthook@latest
```

## 创建表迁移文件(只需要第一次即可,后续可以直接从dms复制对应的建表语句覆盖)
```shell
cd migrations 

goose create change_table_{table_name} sql  # 变更表
goose create create_table_{table_name} sql  # 新建表
make migration
```

### 🧪 运行测试
```bash
make ci-test
```

### 📦 构建项目
```bash
make build
```

## 📚 开发指南

### 🔧 项目定制

作为微服务模板，您可以根据实际需求进行以下定制：

1. **修改项目名称**
   - 更新 `go.mod` 中的模块名
   - 替换所有import路径中的模块引用

2. **调整技术栈**
   - 替换日志库：logrus → zerolog/zap
   - 升级追踪：OpenCensus → OpenTelemetry  
   - 更换ORM：GORM → sqlx/ent

3. **扩展服务类型**
   - 添加新的协议支持（如WebSocket）
   - 集成消息队列（如RabbitMQ、Kafka）
   - 添加定时任务调度

### 🏛 开发流程

推荐的功能开发流程：

```
1. 设计API接口（protobuf）
   ↓
2. 定义Service接口和Repo接口  
   ↓
3. 实现Data层（数据库、缓存、外部服务）
   ↓
4. 实现Service层（业务逻辑）
   ↓  
5. 实现Handler层（API处理）
   ↓
6. 配置路由和中间件
   ↓
7. 编写单元测试
```

### 🧪 测试策略

- **单元测试**：每层独立测试，使用Mock隔离依赖
- **集成测试**：使用TestContainers测试数据库交互
- **API测试**：HTTP/gRPC接口的端到端测试

## 🚢 部署指南

### Docker 部署
```bash
# 构建镜像
docker build -t your-service .

# 运行服务
docker-compose up -d
```

### Kubernetes 部署
项目包含完整的K8s部署配置文件，支持：
- 多环境配置（dev/staging/prod）
- 健康检查和就绪探针
- 资源限制和自动扩缩容
- ConfigMap和Secret管理

## 🔧 开发工具

### Mock生成
使用gomock进行Mock数据生成：
```bash
# 生成所有Mock文件
make generate

# 手动生成Mock（如需要）
//go:generate mockgen -package mocks --destination mocks/service.go . SpecifyInterface
```

### 数据库迁移
```bash
# 创建迁移文件
cd migrations 
goose create create_table_orders sql

# 执行迁移
make migration
```

### Git Hooks
项目使用 [Lefthook](https://lefthook.dev/) 进行代码质量检查：
```bash
# 安装Lefthook
go install github.com/evilmartians/lefthook@latest

# 安装Git Hooks
lefthook install
```

## 📖 API文档

### Protocol Buffers
API接口使用Protocol Buffers定义，提供：
- 强类型的接口契约
- 多语言客户端生成
- 向前/向后兼容性

### 自动文档生成
- API文档自动生成和发布
- 支持Swagger/OpenAPI格式
- 提供在线调试界面

## 🎯 最佳实践

### 🔍 错误处理
- 使用统一的错误处理机制
- 提供清晰的错误堆栈信息
- 区分业务错误和系统错误

### 📊 可观测性
- **日志**：结构化日志，支持链路追踪
- **监控**：Prometheus指标收集
- **告警**：基于Sentry的错误监控

### 🧪 测试覆盖
- 单元测试覆盖率 > 80%
- 集成测试覆盖核心业务流程
- 使用TestContainers进行数据库测试

### 🔐 安全考虑
- JWT认证和授权
- 输入参数验证
- SQL注入防护
- 访问控制和审计日志


## 📄 许可证

本项目基于 MIT 许可证开源 - 详见 [LICENSE](LICENSE) 文件。

