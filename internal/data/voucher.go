package data

import (
	"context"
	"time"

	"example.com/pkg/go-kit/errorx"
	v1 "example.com/platform/bootup/api/order/service/v1"
	"example.com/platform/bootup/internal/model"
	"example.com/platform/bootup/internal/service"
	"example.com/platform/bootup/pkg/tracex"
	"example.com/platform/bootup/util"
)

type voucherRepo struct {
	infra *Infra
	log   tracex.ITraceX
}

func NewVoucherRepo(infra *Infra, log tracex.ITraceX) service.VoucherRepo {
	return &voucherRepo{infra: infra, log: log}
}

func (d *voucherRepo) CreateVoucher(ctx context.Context, voucher *model.Voucher) error {
	session := d.infra.session(ctx)

	if err := session.Create(voucher).Error; err != nil {
		return errorx.Wrap(Err(err), "create voucher failed")
	}

	return nil
}

func (d *voucherRepo) GetVoucherByID(ctx context.Context, voucherID string) (*model.Voucher, error) {
	// 先尝试从缓存获取
	voucher, err := d.infra.cache.GetVoucher(ctx, voucherID)
	if err != nil {
		// 缓存获取失败，记录日志但不阻断业务，继续从数据库获取
		d.log.WithContext(ctx).WithError(err).Error("缓存获取失败，继续从数据库获取")
	}
	if voucher != nil {
		// 缓存命中，直接返回
		d.log.WithContext(ctx).Info("缓存命中，直接返回")
		return voucher, nil
	}

	// 缓存未命中，从数据库获取
	session := d.infra.session(ctx)

	var dbVoucher model.Voucher
	if err := session.Where("voucher_id = ?", voucherID).First(&dbVoucher).Error; err != nil {
		// Err(err) 会根据错误类型返回不同的错误码, 比如 gorm.ErrRecordNotFound 会返回 errorx.ErrPageNotFound(项目统一错误码)
		// 另外这里用 errorx.Wrap 是为了堆栈信息更清晰(在中间件打印的日志以及开发环境的错误信息返回中能更清晰的看到错误堆栈) -- 参考readme问题排查篇
		d.log.WithContext(ctx).WithError(err).Error("数据库获取失败")
		return nil, errorx.Wrap(Err(err), "get voucher failed")
	}

	// 异步写入缓存，不阻断主流程
	go func() {
		// 使用新的context避免父context取消影响缓存操作
		cacheCtx := util.MakeNewContextFromOldOne(ctx)
		if err := d.infra.cache.SetVoucher(cacheCtx, voucherID, &dbVoucher); err != nil {
			d.log.WithContext(ctx).WithError(err).Error("异步写入缓存失败")
		}
		d.log.WithContext(ctx).Info("异步写入缓存成功")
	}()

	return &dbVoucher, nil
}

func (d *voucherRepo) GetUserValidVoucher(ctx context.Context, userID uint64) ([]*model.Voucher, error) {
	var vouchers []*model.Voucher
	now := time.Now().Unix()

	// 查询用户可用的优惠券：状态为1（可用）且未过期
	if err := d.
		infra.
		session(ctx).
		Model(&model.Voucher{}).
		Where("user_id = ? AND status = ? AND valid_time_sec > ?", userID, v1.VoucherStatus_AVAILABLE, now).
		Order("amount DESC, created_at ASC").
		Find(&vouchers).Error; err != nil {
		return nil, errorx.Wrap(Err(err), "get user valid vouchers failed")
	}

	return vouchers, nil
}

func (d *voucherRepo) UsingOneVoucher(ctx context.Context, voucherID uint64, orderID uint64) error {
	session := d.infra.session(ctx)

	// 先获取 voucher_id 用于后续清除缓存
	var voucherStringID string
	if err := session.Model(&model.Voucher{}).
		Where("id = ?", voucherID).
		Pluck("voucher_id", &voucherStringID).Error; err != nil {
		d.log.WithContext(ctx).WithError(err).Warn("获取voucher_id失败，跳过缓存清理")
	}

	// 更新优惠券状态为"正在使用中-已生成订单未支付"（状态4）
	result := session.Model(&model.Voucher{}).
		Where("id = ? AND status = ?", voucherID, v1.VoucherStatus_AVAILABLE). // 只有可用状态的才能更新
		Updates(map[string]interface{}{
			"status":         v1.VoucherStatus_USING, // 正在使用中
			"order_id":       orderID,
			"consume_at_sec": time.Now().Unix(),
		})

	if result.Error != nil {
		return errorx.Wrap(Err(result.Error), "update voucher status failed")
	}

	// 检查是否真的更新了记录
	if result.RowsAffected == 0 {
		return errorx.WithCode(errorx.ErrPageNotFound, "voucher not found or not available")
	}

	// 异步清除缓存
	if voucherStringID != "" {
		go func() {
			cacheCtx := util.MakeNewContextFromOldOne(ctx)
			if err := d.infra.cache.ClearVoucherCache(cacheCtx, voucherStringID); err != nil {
				d.log.WithContext(ctx).WithError(err).Error("清除缓存失败")
			}
		}()
	}

	return nil
}
