GO_FILES=`go list ./... | grep -v -E "mock|test|fake|cmd"`


.PHONY: ci-test
# 测试，在这里写上注释，会自动被加到help里去
ci-test:
	GIN_MODE=release go test $(GO_FILES) -coverprofile .cover.out
	@go tool cover -func .cover.out
	@rm .cover.out

.PHONY: ci-build
# ci 使用的linux下的build
ci-build:
	rm -rf bin
	mkdir -p bin
	GOARCH=amd64 CGO_ENABLED=0 GOOS=linux go build -o bin/asynq ./cmd/asynq
	GOARCH=amd64 CGO_ENABLED=0 GOOS=linux go build -tags=jsoniter -o bin/http ./cmd/http
	GOARCH=amd64 CGO_ENABLED=0 GOOS=linux go build -o bin/grpc ./cmd/grpc
	GOARCH=amd64 CGO_ENABLED=0 GOOS=linux go build -o bin/job ./cmd/job
	GOARCH=amd64 CGO_ENABLED=0 GOOS=linux go build -o bin/kafka_consumer ./cmd/kafka_consumer

.PHONY: build
# mac os 下的build
build:
	rm -rf bin
	mkdir -p bin
	GOARCH=arm64 CGO_ENABLED=0 GOOS=darwin go build -o bin/asynq ./cmd/asynq
	GOARCH=arm64 CGO_ENABLED=0 GOOS=darwin go build -tags=jsoniter -o bin/http ./cmd/http
	GOARCH=arm64 CGO_ENABLED=0 GOOS=darwin go build -o bin/grpc ./cmd/grpc
	GOARCH=arm64 CGO_ENABLED=0 GOOS=darwin go build -o bin/job ./cmd/job
	GOARCH=arm64 CGO_ENABLED=0 GOOS=darwin go build -o bin/kafka_consumer ./cmd/kafka_consumer


.PHONY: update-pb
# 更新pb
update-pb:
	@go get -u company/common/protos@latest
	@go mod tidy

.PHONY: generate
generate:
	@go generate ./internal/service
	@rm -f ./internal/service/wire_gen.go
	@go generate ./internal/service/repo_interface.go
	@wire ./internal/service
	@go generate ./...

.PHONY: migration
# 迁移数据库
migration: start-redis-mysql
	@./script/db.sh migration

.PHONY: start-redis-mysql
start-redis-mysql:
	@./script/db.sh start

.PHONY: shutdown-redis-mysql
shutdown-redis-mysql:
	@./script/db.sh shutdown

.PHONY: local-data-init
local-data-init: migration
	@./script/db.sh import
	@./script/port-forward.sh start

.PHONY: local-data-clean
local-data-clean: start-redis-mysql
	@./script/db.sh clean
	@./script/port-forward.sh stop

.PHONY: forward-status
# 进行端口映射
forward-status:
	@./script/port-forward.sh status


.PHONY: wire-gen
wire-gen:
	@wire ./cmd/http
	@wire ./cmd/job
	@wire ./cmd/asynq
	@wire ./cmd/kafka_consumer
	@wire ./service
	@wire ./data


.PHONY: install-tools
# 安装开发工具
install-tools:
	@go install gorm.io/gen/tools/gentool@latest
	@go install github.com/pressly/goose/v3/cmd/goose@latest
	@go install github.com/swaggo/swag/cmd/swag@latest
	@go install github.com/google/wire/cmd/wire@latest
	@go install github.com/evilmartians/lefthook@latest


.PHONY: proto-gen
# proto生成go代码
proto-gen:
	@protoc --go_out=. --go-grpc_out=. --proto_path=./api --proto_path=./api/third_party ./api/order/service/v1/order.proto


# show help
help:
	@echo ''
	@echo 'Usage:'
	@echo ' make [target]'
	@echo ''
	@echo 'Targets:'
	@awk '/^[a-zA-Z\-\_0-9]+:/ { \
	helpMessage = match(lastLine, /^# (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")-1); \
			helpMessage = substr(lastLine, RSTART + 2, RLENGTH); \
			printf "\033[36m%-22s\033[0m %s\n", helpCommand,helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help