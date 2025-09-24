package cache

import (
	"context"
	"net"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"go.opencensus.io/trace"
	"example.com/hunter/oc-wrapper/defines"
	"example.com/hunter/oc-wrapper/env"
	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/internal/data/cache/types"
)

type Client struct {
	*redis.Client
	keyFunc types.KeyFunc
}

func NewCacheRepo(cli *redis.Client, keyFunc types.KeyFunc) *Client {
	return &Client{
		Client:  cli,
		keyFunc: keyFunc,
	}
}

// NewRedisClient creates a new Redis client with go-redis v9 and OpenCensus tracing
func NewRedisClient(cfg *conf.Config) *redis.Client {
	rdsOpts := &redis.Options{
		Addr: cfg.RedisAddr(),
		DB:   cfg.RedisDBNum(),

		// Connection pool settings
		PoolSize:       10, // 连接池大小
		MaxActiveConns: 256,
		MaxIdleConns:   64,

		// Timeout settings
		DialTimeout:     5 * time.Second,   // 连接超时
		ReadTimeout:     3 * time.Second,   // 读超时
		WriteTimeout:    3 * time.Second,   // 写超时
		PoolTimeout:     4 * time.Second,   // 连接池超时
		ConnMaxIdleTime: 300 * time.Second, // 空闲连接超时

		// Retry settings
		MaxRetries: 3, // 最大重试次数
	}
	if cfg.Redis.Dial > 0 {
		rdsOpts.DialTimeout = time.Duration(cfg.Redis.Dial) * time.Second
	}
	if cfg.Redis.Read > 0 {
		rdsOpts.ReadTimeout = time.Duration(cfg.Redis.Read) * time.Second
	}
	if cfg.Redis.Write > 0 {
		rdsOpts.WriteTimeout = time.Duration(cfg.Redis.Write) * time.Second
	}
	if cfg.Redis.Retry > 0 {
		rdsOpts.MaxRetries = cfg.Redis.Retry
	}
	if cfg.Redis.MaxConnLifetimeSec > 0 {
		rdsOpts.ConnMaxLifetime = time.Duration(cfg.Redis.MaxConnLifetimeSec) * time.Second
	}
	if cfg.Redis.MaxActive > 0 {
		rdsOpts.MaxActiveConns = cfg.Redis.MaxActive
		rdsOpts.MaxIdleConns = cfg.Redis.MaxActive
	}

	cli := redis.NewClient(rdsOpts)

	// 添加 OpenCensus tracing hook，保持与原有redigo实现一致的属性
	cli.AddHook(&tracingHook{
		redisAddr: cfg.RedisAddr(),
	})

	// 测试连接 - v9 需要 context
	ctx := context.Background()
	pong, err := cli.Ping(ctx).Result()
	if err != nil {
		logrus.Fatalf("Redis connection failed: %v", err)
	}

	logrus.Infof("Redis connected successfully: %s", pong)
	return cli
}

// tracingHook implements redis.Hook for OpenCensus tracing
// 保持与原有redigo实现一致的tracing属性
type tracingHook struct {
	redisAddr string
}

func (h *tracingHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		ctx, span := trace.StartSpan(ctx, "redis.dial")
		defer span.End()

		// 使用与原有redigo实现完全一致的属性
		span.AddAttributes(
			trace.StringAttribute(defines.SERVICE_NAME, env.GetServiceName()),
			trace.StringAttribute(defines.SERVICE_REMOTE_KIND, defines.SERVICE_KIND_REDIS),
			trace.StringAttribute(defines.SERVICE_HOST_NAME, env.GetHostName()),
			trace.StringAttribute(defines.SERVICE_REMOTE_ADDR, h.redisAddr),
		)

		return next(ctx, network, addr)
	}
}

func (h *tracingHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		ctx, span := trace.StartSpan(ctx, "redis."+cmd.Name())
		defer span.End()

		// 使用与原有redigo实现完全一致的属性
		span.AddAttributes(
			trace.StringAttribute(defines.SERVICE_NAME, env.GetServiceName()),
			trace.StringAttribute(defines.SERVICE_REMOTE_KIND, defines.SERVICE_KIND_REDIS),
			trace.StringAttribute(defines.SERVICE_HOST_NAME, env.GetHostName()),
			trace.StringAttribute(defines.SERVICE_REMOTE_ADDR, h.redisAddr),
		)

		err := next(ctx, cmd)
		if err != nil && err != redis.Nil {
			span.SetStatus(trace.Status{
				Code:    trace.StatusCodeUnknown,
				Message: err.Error(),
			})
		}

		return err
	}
}

func (h *tracingHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		ctx, span := trace.StartSpan(ctx, "redis.pipeline")
		defer span.End()

		// 使用与原有redigo实现完全一致的属性
		span.AddAttributes(
			trace.StringAttribute(defines.SERVICE_NAME, env.GetServiceName()),
			trace.StringAttribute(defines.SERVICE_REMOTE_KIND, defines.SERVICE_KIND_REDIS),
			trace.StringAttribute(defines.SERVICE_HOST_NAME, env.GetHostName()),
			trace.StringAttribute(defines.SERVICE_REMOTE_ADDR, h.redisAddr),
		)

		err := next(ctx, cmds)
		if err != nil {
			span.SetStatus(trace.Status{
				Code:    trace.StatusCodeUnknown,
				Message: err.Error(),
			})
		}

		return err
	}
}

func NewRedisKeyFunc() types.KeyFunc {
	return types.Key
}

// GetCacheClient returns the cache client instance
func (c *Client) GetCacheClient() *Client {
	return c
}
