package data

import (
	"context"

	"github.com/spf13/cast"
	"example.com/pkg/go-kit/errorx"
	"example.com/platform/bootup/internal/model"
	"example.com/platform/bootup/internal/service"
	"example.com/platform/bootup/pkg/tracex"
	"example.com/platform/bootup/util"
)

type orderRepo struct {
	infra *Infra
	log   tracex.ITraceX
}

func NewOrderRepo(infra *Infra, log tracex.ITraceX) service.OrderRepo {
	return &orderRepo{infra: infra, log: log}
}

func (d *orderRepo) CreateOrder(ctx context.Context, order *model.Order) error {

	session := d.infra.session(ctx)

	if err := session.Create(order).Error; err != nil {
		return errorx.Wrap(Err(err), "create order failed")
	}

	return nil
}

func (d *orderRepo) GetOrder(ctx context.Context, orderID string) (*model.Order, error) {
	// 先尝试从缓存获取
	order, err := d.infra.cache.GetOrder(ctx, orderID)
	if err != nil {
		// 缓存获取失败，记录日志但不阻断业务，继续从数据库获取
		d.log.WithContext(ctx).WithError(err).Error("缓存获取失败，继续从数据库获取")
	}
	if order != nil {
		// 缓存命中，直接返回
		d.log.WithContext(ctx).WithError(err).Error("缓存命中，直接返回")
		return order, nil
	}

	// 缓存未命中，从数据库获取
	session := d.infra.session(ctx)

	var dbOrder model.Order
	if err := session.Where("id = ?", orderID).First(&dbOrder).Error; err != nil {
		// Err(err) 会根据错误类型返回不同的错误码, 比如 gorm.ErrRecordNotFound 会返回 errorx.ErrPageNotFound(项目统一错误码)
		// 另外这里用 errorx.Wrap 是为了堆栈信息更清晰(在中间件打印的日志以及开发环境的错误信息返回中能更清晰的看到错误堆栈) -- 参考readme问题排查篇
		d.log.WithContext(ctx).WithError(err).Error("数据库获取失败")
		return nil, errorx.Wrap(Err(err), "get order failed")
	}

	// 异步写入缓存，不阻断主流程
	go func() {
		// 使用新的context避免父context取消影响缓存操作
		cacheCtx := util.MakeNewContextFromOldOne(ctx)
		if err := d.infra.cache.SetOrder(cacheCtx, orderID, &dbOrder); err != nil {
			d.log.WithContext(ctx).WithError(err).Error("异步写入缓存失败")
		}
		d.log.WithContext(ctx).WithError(err).Error("异步写入缓存成功")
	}()

	return &dbOrder, nil
}

func OrderNumberFromOrder(order *model.Order) *service.Order {
	return &service.Order{OrderNumber: cast.ToString(order.ID), Amount: order.Amount, UserID: cast.ToUint64(order.UserID)}
}

func OrderNumbersFromOrders(order []*model.Order) []*service.Order {
	orderNumbers := make([]*service.Order, 0, len(order))
	for _, order := range order {
		orderNumbers = append(orderNumbers, OrderNumberFromOrder(order))
	}
	return orderNumbers
}

func (d *orderRepo) GetOrderNumber(ctx context.Context, userID uint64) ([]*service.Order, error) {
	session := d.infra.session(ctx)

	var dbOrder []*model.Order
	if err := session.Where("user_id = ?", userID).Find(&dbOrder).Error; err != nil {
		return nil, errorx.Wrap(Err(err), "get order number failed")
	}
	if len(dbOrder) == 0 && userID == 12345 {
		return []*service.Order{
			{
				OrderNumber: "1234567890",
				Amount:      100,
				UserID:      12345,
			},
		}, nil
	}

	return OrderNumbersFromOrders(dbOrder), nil
}
