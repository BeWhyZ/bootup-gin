package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"example.com/pkg/go-kit/errorx"
)

const (
	// DashboardCacheExpiration 仪表板数据缓存过期时间 暂时缓存1天
	DashboardCacheExpiration = 24 * time.Hour
)

func (c *Client) getDashboardKey(userID uint64) string {
	return c.keyFunc("dashboard", userID)
}

// GetDashboard 获取仪表板数据缓存
func (c *Client) GetDashboard(ctx context.Context, userID uint64) ([]byte, error) {
	key := c.getDashboardKey(userID)

	val, err := c.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil // 缓存不存在，返回 nil
	}
	if err != nil {
		return nil, errorx.WrapC(err, errorx.ErrUnknown, "get dashboard failed")
	}

	return val, nil
}

// SetDashboard 设置仪表板数据缓存
func (c *Client) SetDashboard(ctx context.Context, userID uint64, data []byte) error {
	key := c.getDashboardKey(userID)

	// 使用 Set 方法设置缓存，带过期时间
	err := c.Set(ctx, key, data, DashboardCacheExpiration).Err()
	if err != nil {
		return errorx.WrapC(err, errorx.ErrUnknown, "SetDashboard failed")
	}

	return nil
}

// ClearDashboardCache 清除仪表板数据缓存
func (c *Client) ClearDashboardCache(ctx context.Context, userID uint64) error {
	key := c.getDashboardKey(userID)

	err := c.Del(ctx, key).Err()
	if err != nil {
		return errorx.WrapC(err, errorx.ErrUnknown, "ClearDashboardCache failed")
	}

	return nil
}
