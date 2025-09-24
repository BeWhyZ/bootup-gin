package mock

import (
	"time"

	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/cast"
	"example.com/platform/bootup/internal/data/cache/types"
)

var Provider = wire.NewSet(NewMockRedisClient, NewMockKeyFunc)

func NewMockRedisClient() *redis.Client {
	// 创建一个用于测试的 Redis client
	// 在实际测试中，你可能想要使用 redis mock 或者 miniredis
	return redis.NewClient(&redis.Options{
		Addr: "localhost:6379", // 测试地址
		DB:   1,                // 使用测试数据库
	})
}

func NewMockKeyFunc() types.KeyFunc {
	now := cast.ToString(time.Now().UnixNano())
	return func(keys ...interface{}) string {
		allKeys := make([]interface{}, 0, len(keys)+1)
		allKeys = append(allKeys, now)
		allKeys = append(allKeys, keys...)
		return types.Key(allKeys...)
	}
}
