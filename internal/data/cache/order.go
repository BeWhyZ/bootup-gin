package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	"example.com/pkg/go-kit/errorx"
	"example.com/platform/bootup/internal/model"
)

const (
	// OrderCacheExpiration 订单数据缓存过期时间 15分钟
	OrderCacheExpiration = 15 * time.Minute
)

func (c *Client) getOrderKey(orderID string) string {
	return c.keyFunc("order", orderID)
}

// GetOrder 获取订单缓存
func (c *Client) GetOrder(ctx context.Context, orderID string) (*model.Order, error) {
	key := c.getOrderKey(orderID)

	val, err := c.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil // 缓存不存在，返回 nil
	}
	if err != nil {
		return nil, errorx.WrapC(err, errorx.ErrUnknown, "get order cache failed")
	}

	var order model.Order
	if err := json.Unmarshal(val, &order); err != nil {
		return nil, errorx.WrapC(err, errorx.ErrUnknown, "unmarshal order cache failed")
	}

	return &order, nil
}

// SetOrder 设置订单缓存
func (c *Client) SetOrder(ctx context.Context, orderID string, order *model.Order) error {
	key := c.getOrderKey(orderID)

	data, err := json.Marshal(order)
	if err != nil {
		return errorx.WrapC(err, errorx.ErrUnknown, "marshal order failed")
	}

	// 使用 Set 方法设置缓存，带过期时间
	err = c.Set(ctx, key, data, OrderCacheExpiration).Err()
	if err != nil {
		return errorx.WrapC(err, errorx.ErrUnknown, "set order cache failed")
	}

	return nil
}

// ClearOrderCache 清除订单缓存
func (c *Client) ClearOrderCache(ctx context.Context, orderID string) error {
	key := c.getOrderKey(orderID)

	err := c.Del(ctx, key).Err()
	if err != nil {
		return errorx.WrapC(err, errorx.ErrUnknown, "clear order cache failed")
	}

	return nil
}
