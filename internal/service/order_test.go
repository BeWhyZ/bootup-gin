package service

import (
	"context"
	"testing"

	pbbootup "example.com/common/protos/platform/bootup/bootup_go_proto"
	v1 "example.com/platform/bootup/api/order/service/v1"
	"example.com/platform/bootup/internal/model"
	"example.com/platform/bootup/internal/model/gen"
	"example.com/platform/bootup/pkg/tracex"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func NewMockBootupImpl(ctl *gomock.Controller) *BootupImpl {
	tx := NewMockTxRepo(ctl)
	tx.EXPECT().
		Transaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).AnyTimes()
	return &BootupImpl{
		orderRepo:   NewMockOrderRepo(ctl),
		tx:          tx,
		voucherRepo: NewMockVoucherRepo(ctl),
		userRepo:    NewMockUserRepo(ctl),
		log:         tracex.NewLogger(),
	}
}

func TestCreateOrder_WithVoucher(t *testing.T) {
	ctl := gomock.NewController(t)
	defer ctl.Finish()

	// 手动创建 BootupImpl 实例
	bootupRepo := NewMockBootupImpl(ctl)

	// 模拟用户有一张50元的优惠券
	mockVouchers := []*model.Voucher{
		{
			Voucher: gen.Voucher{
				ID:           1,
				VoucherID:    "VOUCHER_123",
				UserID:       123,
				Amount:       50,
				Status:       int32(v1.VoucherStatus_AVAILABLE),
				ValidTimeSec: 9999999999, // 未过期
			},
		},
	}

	// Mock 获取用户可用优惠券
	bootupRepo.voucherRepo.(*MockVoucherRepo).EXPECT().
		GetUserValidVoucher(gomock.Any(), uint64(123)).
		Return(mockVouchers, nil)

	// Mock 创建订单
	bootupRepo.orderRepo.(*MockOrderRepo).EXPECT().
		CreateOrder(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, order *model.Order) error {
			// 验证订单的基本信息
			require.Equal(t, int64(123), order.Order.UserID)
			require.Equal(t, int64(100), order.Order.Amount)
			require.Contains(t, order.Order.OrderNumber, "ORD-123-")
			require.Equal(t, "pending", order.Order.Status)

			// 验证优惠券相关字段
			require.Equal(t, uint64(1), order.Order.VoucherID)     // 使用了优惠券ID
			require.Equal(t, int64(50), order.Order.VoucherAmount) // 优惠券金额50元
			require.Equal(t, int64(50), order.Order.PayAmount)     // 实付金额 = 100 - 50 = 50

			// 设置订单ID模拟数据库自动生成
			order.Order.ID = 1001
			return nil
		})

	// Mock 更新优惠券状态
	bootupRepo.voucherRepo.(*MockVoucherRepo).EXPECT().
		UsingOneVoucher(gomock.Any(), uint64(1), uint64(1001)).
		Return(nil)

	// Mock 更新用户状态（用完最后一张优惠券）
	bootupRepo.userRepo.(*MockUserRepo).EXPECT().
		UpdateUserVoucherStatus(gomock.Any(), uint64(123), false).
		Return(nil)

	// 测试请求
	order := &pbbootup.CreateOrderRequest{
		UserId: "123",
		Amount: 100,
	}

	// 现在可以运行完整的测试了
	resp, err := bootupRepo.CreateOrder(context.Background(), order)

	// 验证结果
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Contains(t, resp.OrderNumber, "ORD-123-")

}

func TestCreateOrder_MultipleVouchers(t *testing.T) {
	ctl := gomock.NewController(t)
	defer ctl.Finish()

	// 创建 mock BootupImpl 实例
	bootupRepo := NewMockBootupImpl(ctl)

	// 模拟用户有多张优惠券，金额最大的是100元
	mockVouchers := []*model.Voucher{
		{
			Voucher: gen.Voucher{
				ID:           3,
				VoucherID:    "VOUCHER_100",
				UserID:       456,
				Amount:       100, // 最大金额优惠券
				Status:       int32(v1.VoucherStatus_AVAILABLE),
				ValidTimeSec: 9999999999,
			},
		},
		{
			Voucher: gen.Voucher{
				ID:           1,
				VoucherID:    "VOUCHER_30",
				UserID:       456,
				Amount:       30,
				Status:       int32(v1.VoucherStatus_AVAILABLE),
				ValidTimeSec: 9999999999,
			},
		},
		{
			Voucher: gen.Voucher{
				ID:           2,
				VoucherID:    "VOUCHER_50",
				UserID:       456,
				Amount:       50,
				Status:       int32(v1.VoucherStatus_AVAILABLE),
				ValidTimeSec: 9999999999,
			},
		},
	}

	// Mock 获取用户可用优惠券（返回按金额降序排列）
	bootupRepo.voucherRepo.(*MockVoucherRepo).EXPECT().
		GetUserValidVoucher(gomock.Any(), uint64(456)).
		Return(mockVouchers, nil)

	// Mock 创建订单
	bootupRepo.orderRepo.(*MockOrderRepo).EXPECT().
		CreateOrder(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, order *model.Order) error {
			// 验证选择了金额最大的优惠券（100元）
			require.Equal(t, uint64(3), order.Order.VoucherID)      // 使用了ID为3的优惠券
			require.Equal(t, int64(100), order.Order.VoucherAmount) // 优惠券金额100元
			require.Equal(t, int64(50), order.Order.PayAmount)      // 实付金额 = 150 - 100 = 50
			require.Equal(t, int64(150), order.Order.Amount)        // 订单原金额150

			order.Order.ID = 2001
			return nil
		})

	// Mock 更新优惠券状态（更新ID为3的优惠券）
	bootupRepo.voucherRepo.(*MockVoucherRepo).EXPECT().
		UsingOneVoucher(gomock.Any(), uint64(3), uint64(2001)).
		Return(nil)

	// Mock 更新用户状态（还有其他优惠券，不是最后一张）
	// 注意：由于还有剩余优惠券，不会调用 UpdateUserVoucherStatus

	// 测试请求
	order := &pbbootup.CreateOrderRequest{
		UserId: "456",
		Amount: 150,
	}

	resp, err := bootupRepo.CreateOrder(context.Background(), order)

	// 验证结果
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Contains(t, resp.OrderNumber, "ORD-456-")
}

// TestCreateOrder_NoVoucher 测试没有可用优惠券的订单创建
func TestCreateOrder_NoVoucher(t *testing.T) {
	ctl := gomock.NewController(t)
	defer ctl.Finish()

	// 创建 mock BootupImpl 实例
	bootupRepo := NewMockBootupImpl(ctl)

	// Mock 获取用户可用优惠券 - 没有可用优惠券
	bootupRepo.voucherRepo.(*MockVoucherRepo).EXPECT().
		GetUserValidVoucher(gomock.Any(), uint64(456)).
		Return([]*model.Voucher{}, nil)

	// Mock 创建订单
	bootupRepo.orderRepo.(*MockOrderRepo).EXPECT().
		CreateOrder(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, order *model.Order) error {
			// 验证订单基本信息
			require.Equal(t, int64(456), order.Order.UserID)
			require.Equal(t, int64(100), order.Order.Amount)
			require.Contains(t, order.Order.OrderNumber, "ORD-456-")
			require.Equal(t, "pending", order.Order.Status)

			// 验证没有使用优惠券
			require.Equal(t, uint64(0), order.Order.VoucherID)
			require.Equal(t, int64(0), order.Order.VoucherAmount)
			require.Equal(t, int64(100), order.Order.PayAmount) // 实付 = 订单金额

			// 设置订单ID模拟数据库自动生成
			order.Order.ID = 1002
			return nil
		})

	// 没有优惠券的情况下，不会调用 UsingOneVoucher 和 UpdateUserVoucherStatus

	// 测试请求
	order := &pbbootup.CreateOrderRequest{
		UserId: "456",
		Amount: 100,
	}

	resp, err := bootupRepo.CreateOrder(context.Background(), order)

	// 验证结果
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Contains(t, resp.OrderNumber, "ORD-456-")
}

func TestGetOrderNumber_Success(t *testing.T) {
	ctl := gomock.NewController(t)
	defer ctl.Finish()

	// 创建 mock BootupImpl 实例（仅需要基础依赖）
	bootupRepo := NewMockBootupImpl(ctl)

	// Mock data - 模拟返回的订单数据
	mockOrders := []*Order{
		{
			UserID:      123,
			Amount:      1000,
			OrderNumber: "ORDER123456",
		},
		{
			UserID:      123,
			Amount:      2000,
			OrderNumber: "ORDER789012",
		},
	}

	// Mock GetOrderNumber 方法
	bootupRepo.orderRepo.(*MockOrderRepo).EXPECT().
		GetOrderNumber(gomock.Any(), uint64(123)).
		Return(mockOrders, nil)

	// 执行测试
	req := &v1.GetOrderNumberRequest{
		UserId: 123,
	}

	resp, err := bootupRepo.GetOrderNumber(context.Background(), req)

	// 验证结果
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Len(t, resp.Orders, 2)
	require.Equal(t, "ORDER123456", resp.Orders[0].OrderNumber)
	require.Equal(t, int64(1000), resp.Orders[0].Amount)
	require.Equal(t, "ORDER789012", resp.Orders[1].OrderNumber)
	require.Equal(t, int64(2000), resp.Orders[1].Amount)
}
