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
	// VoucherCacheExpiration 优惠券数据缓存过期时间 30分钟
	VoucherCacheExpiration = 30 * time.Minute
)

func (c *Client) getVoucherKey(voucherID string) string {
	return c.keyFunc("voucher", voucherID)
}

// GetVoucher 获取优惠券缓存
func (c *Client) GetVoucher(ctx context.Context, voucherID string) (*model.Voucher, error) {
	key := c.getVoucherKey(voucherID)

	val, err := c.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil // 缓存不存在，返回 nil
	}
	if err != nil {
		return nil, errorx.WrapC(err, errorx.ErrUnknown, "get voucher cache failed")
	}

	var voucher model.Voucher
	if err := json.Unmarshal(val, &voucher); err != nil {
		return nil, errorx.WrapC(err, errorx.ErrUnknown, "unmarshal voucher cache failed")
	}

	return &voucher, nil
}

// SetVoucher 设置优惠券缓存
func (c *Client) SetVoucher(ctx context.Context, voucherID string, voucher *model.Voucher) error {
	key := c.getVoucherKey(voucherID)

	data, err := json.Marshal(voucher)
	if err != nil {
		return errorx.WrapC(err, errorx.ErrUnknown, "marshal voucher failed")
	}

	// 使用 Set 方法设置缓存，带过期时间
	err = c.Set(ctx, key, data, VoucherCacheExpiration).Err()
	if err != nil {
		return errorx.WrapC(err, errorx.ErrUnknown, "set voucher cache failed")
	}

	return nil
}

// ClearVoucherCache 清除优惠券缓存
func (c *Client) ClearVoucherCache(ctx context.Context, voucherID string) error {
	key := c.getVoucherKey(voucherID)

	err := c.Del(ctx, key).Err()
	if err != nil {
		return errorx.WrapC(err, errorx.ErrUnknown, "clear voucher cache failed")
	}

	return nil
}
