package service

import (
	"context"
	"fmt"
	"time"

	pbbootup "example.com/common/protos/platform/bootup/bootup_go_proto"
	"example.com/pkg/go-kit/errorx"
	v1 "example.com/platform/bootup/api/order/service/v1"
	"example.com/platform/bootup/internal/model"
	"example.com/platform/bootup/internal/model/gen"
	"example.com/platform/bootup/util"

	"github.com/spf13/cast"
)

func (b *BootupImpl) CreateOrder(ctx context.Context, order *pbbootup.CreateOrderRequest) (*pbbootup.CreateOrderResponse, error) {
	b.log.WithContext(ctx).WithField("user_id", order.GetUserId()).WithField("amount", order.GetAmount()).Info("开始创建订单")

	// 生成订单号
	orderNumber := fmt.Sprintf("ORD-%s-%d", order.GetUserId(), time.Now().UnixNano())

	var createdOrder *model.Order
	err := b.tx.Transaction(ctx, func(ctx context.Context) error {
		// 1. 获取用户最大的可用优惠券（状态为1且未过期，按金额降序排列）
		userID := cast.ToUint64(order.GetUserId())
		vouchers, err := b.voucherRepo.GetUserValidVoucher(ctx, userID)
		if err != nil {
			return errorx.Wrap(err, "获取用户可用优惠券失败")
		}

		var maxVoucher *model.Voucher
		if len(vouchers) > 0 {
			// 获取金额最大的可用优惠券
			maxVoucher = vouchers[0]
		}

		// 2. 计算订单金额和优惠券使用情况
		var voucherID uint64 = 0
		var voucherAmount int64 = 0
		payAmount := order.GetAmount()

		if maxVoucher != nil {
			voucherID = maxVoucher.ID
			voucherAmount = maxVoucher.Amount
			// 计算实际支付金额
			payAmount = order.GetAmount() - voucherAmount
			if payAmount < 0 {
				payAmount = 0
			}

			b.log.WithContext(ctx).WithField("voucher_id", voucherID).
				WithField("voucher_amount", voucherAmount).
				WithField("original_amount", order.GetAmount()).
				WithField("pay_amount", payAmount).
				Info("找到可用优惠券")
		}

		// 3. 创建订单
		createdOrder = &model.Order{
			Order: gen.Order{
				OrderNumber:   orderNumber,
				UserID:        cast.ToInt64(order.GetUserId()),
				Amount:        order.GetAmount(),
				VoucherID:     voucherID,
				VoucherAmount: voucherAmount,
				PayAmount:     payAmount,
				Status:        "pending",
			},
			ItemIds: model.Slice[uint64]{1, 2, 3},
		}

		if err := b.orderRepo.CreateOrder(ctx, createdOrder); err != nil {
			return errorx.Wrap(err, "创建订单失败")
		}

		// 4. 如果使用了优惠券，更新优惠券状态
		if maxVoucher != nil {
			if err := b.voucherRepo.UsingOneVoucher(ctx, maxVoucher.ID, uint64(createdOrder.Order.ID)); err != nil {
				return errorx.Wrap(err, "更新优惠券状态失败")
			}
		}

		// 5. 检查用户是否还有其他可用优惠券，更新用户状态（可选）
		// 注意：在事务内部检查剩余优惠券时，需要考虑当前使用的优惠券状态已经更新
		// 所以我们可以通过原始优惠券列表来判断
		hasValidVouchers := len(vouchers) > 1 // 如果原来有多张，现在用了一张，还有剩余
		if maxVoucher != nil && !hasValidVouchers {
			// 如果刚使用了最后一张优惠券，可以更新用户的优惠券状态
			if err := b.userRepo.UpdateUserVoucherStatus(ctx, userID, false); err != nil {
				b.log.WithContext(ctx).WithError(err).Warn("更新用户优惠券状态失败，不影响订单创建")
			}
		}

		return nil
	})

	if err != nil {
		b.log.WithContext(ctx).WithError(err).Error("创建订单失败")
		return nil, errorx.Wrap(err, "create order failed")
	}

	b.log.WithContext(ctx).WithField("order_number", orderNumber).
		WithField("order_id", createdOrder.Order.ID).
		WithField("voucher_id", createdOrder.Order.VoucherID).
		WithField("voucher_amount", createdOrder.Order.VoucherAmount).
		WithField("pay_amount", createdOrder.Order.PayAmount).
		Info("订单创建成功")

	return &pbbootup.CreateOrderResponse{
		OrderNumber: orderNumber,
	}, nil
}

func (b *BootupImpl) GetOrder(ctx context.Context, orderID string) (*pbbootup.GetOrderResponse, error) {
	b.log.WithContext(ctx).WithField("order_id", orderID).Info("开始获取订单")

	// 从仓库层获取订单数据（已集成缓存）
	order, err := b.orderRepo.GetOrder(ctx, orderID)
	if err != nil {
		b.log.WithContext(ctx).WithField("order_id", orderID).WithError(err).Error("获取订单失败")
		return nil, errorx.Wrap(err, "get order failed")
	}

	// 转换为 protobuf 响应格式
	// 注意：由于无法访问具体的 protobuf 定义，这里使用推测的字段名
	// 实际字段名需要根据 .proto 文件进行调整
	response := &pbbootup.GetOrderResponse{
		// 这些字段名需要根据实际的 protobuf 定义进行调整
		Order: &pbbootup.Order{
			OrderNumber: order.OrderNumber,
			Amount:      order.Amount,
		},
	}

	// TODO: 根据实际 protobuf 文件定义更新字段映射

	b.log.WithContext(ctx).WithField("order_id", orderID).Info("获取订单成功")
	return response, nil
}

func (b *BootupImpl) ListOrders(ctx context.Context, userID string) ([]*pbbootup.GetOrderListResponse, error) {
	return nil, nil
}

func (b *BootupImpl) GetOrderNumber(ctx context.Context, req *v1.GetOrderNumberRequest) (*v1.GetOrderNumberResponse, error) {
	b.log.WithContext(ctx).WithField("user_id", req.GetUserId()).Info("开始获取用户订单号")

	orders, err := b.orderRepo.GetOrderNumber(ctx, req.GetUserId())
	if err != nil {
		b.log.WithContext(ctx).WithField("user_id", req.GetUserId()).WithError(err).Error("获取用户订单号失败")
		return nil, errorx.Wrap(err, "get order number failed")
	}
	resp := &v1.GetOrderNumberResponse{
		Orders: make([]*v1.OrderNumber, 0, len(orders)),
	}
	for _, order := range orders {
		resp.Orders = append(resp.Orders, order.IntoOrderNumber())
	}

	b.log.WithContext(ctx).WithField("user_id", req.GetUserId()).WithField("order_count", len(orders)).Info("获取用户订单号成功")
	return resp, nil
}

// CreateVoucher 创建优惠券
func (b *BootupImpl) CreateVoucher(ctx context.Context, req *v1.CreateVoucherRequest) (*v1.CreateVoucherResponse, error) {
	b.log.WithContext(ctx).WithField("user_id", req.GetUserId()).WithField("amount", req.GetAmount()).Info("开始创建优惠券")

	// 基本参数验证
	if req.GetUserId() == 0 {
		err := errorx.WithCode(errorx.ErrBind, "user_id is required")
		b.log.WithContext(ctx).WithError(err).Error("创建优惠券失败：用户ID为空")
		return nil, err
	}
	if req.GetAmount() <= 0 {
		err := errorx.WithCode(errorx.ErrBind, "amount must be greater than 0")
		b.log.WithContext(ctx).WithError(err).Error("创建优惠券失败：金额必须大于0")
		return nil, err
	}

	// 设置优惠券有效期（默认30天）
	now := time.Now()
	validTime := uint64(now.AddDate(0, 0, 30).Unix()) // 30天后过期
	// 生成优惠券ID
	voucherID, err := generateVoucherID()
	if err != nil {
		b.log.WithContext(ctx).WithError(err).Error("生成优惠券ID失败")
		return nil, errorx.Wrap(err, "generate voucher id failed")
	}

	// 创建优惠券对象
	voucher := &model.Voucher{
		Voucher: gen.Voucher{
			VoucherID:    voucherID,
			UserID:       req.GetUserId(),
			Amount:       req.GetAmount(),
			ValidTimeSec: validTime,
		},
		Status: v1.VoucherStatus_AVAILABLE, // 可用状态

	}

	// 保存到数据库
	err = b.tx.Transaction(ctx, func(ctx context.Context) error {
		err := b.voucherRepo.CreateVoucher(ctx, voucher)
		if err != nil {
			b.log.WithContext(ctx).WithError(err).Error("保存优惠券失败")
			return errorx.Wrap(err, "create voucher failed")
		}
		err = b.userRepo.UpdateUserVoucherStatus(ctx, req.GetUserId(), true)
		if err != nil {
			b.log.WithContext(ctx).WithError(err).Error("更新用户优惠券状态失败")
			err = nil // 不影响创建优惠券
		}
		return nil
	})

	if err != nil {
		b.log.WithContext(ctx).WithError(err).Error("创建优惠券失败")
		return nil, errorx.Wrap(err, "create voucher failed")
	}

	b.log.WithContext(ctx).WithField("voucher_id", voucherID).WithField("user_id", req.GetUserId()).Info("优惠券创建成功")
	return &v1.CreateVoucherResponse{
		VoucherId: voucherID,
	}, nil
}

// GetVoucher 获取优惠券信息
func (b *BootupImpl) GetVoucher(ctx context.Context, req *v1.GetVoucherRequest) (*v1.GetVoucherResponse, error) {
	b.log.WithContext(ctx).WithField("voucher_id", req.GetVoucherId()).Info("开始获取优惠券")

	// 参数验证
	if req.GetVoucherId() == "" {
		err := errorx.WithCode(errorx.ErrBind, "voucher_id is required")
		b.log.WithContext(ctx).WithError(err).Error("获取优惠券失败：优惠券ID为空")
		return nil, err
	}

	// 从仓库层获取优惠券数据
	voucher, err := b.voucherRepo.GetVoucherByID(ctx, req.GetVoucherId())
	if err != nil {
		b.log.WithContext(ctx).WithField("voucher_id", req.GetVoucherId()).WithError(err).Error("获取优惠券失败")
		return nil, errorx.Wrap(err, "get voucher failed")
	}

	// 检查优惠券是否过期
	now := time.Now().Unix()
	status := v1.VoucherStatus_Enum(voucher.Status)
	if status == v1.VoucherStatus_AVAILABLE && uint64(now) > voucher.ValidTimeSec {
		// 更新状态为已过期
		status = v1.VoucherStatus_EXPIRED
		// 这里可以选择是否更新数据库中的状态，根据业务需求决定
	}

	// 转换为 protobuf 响应格式
	response := &v1.GetVoucherResponse{
		Voucher: &v1.Voucher{
			VoucherId: voucher.VoucherID,
			Amount:    voucher.Amount,
			Status:    status,
			ValidTime: int64(voucher.ValidTimeSec), // 有效开始时间
			ExpiredAt: int64(voucher.ValidTimeSec), // 过期时间（目前使用相同值）
			ConsumeAt: int64(voucher.ConsumeAtSec),
		},
	}

	b.log.WithContext(ctx).WithField("voucher_id", req.GetVoucherId()).Info("获取优惠券成功")
	return response, nil
}

// generateVoucherID 生成优惠券ID
func generateVoucherID() (string, error) {
	voucherID := util.CreateULID()
	return voucherID, nil
}
