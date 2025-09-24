package service

import (
	"context"

	pbbootup "example.com/common/protos/platform/bootup/bootup_go_proto"
	v1 "example.com/platform/bootup/api/order/service/v1"
	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/pkg/tracex"
)

var _ BootupUseCase = (*BootupImpl)(nil)

type BootupUseCase interface {
	// 关于service层所需要的数据结构应该都由service层来定义。目的是减少耦合。
	// 为什么禁止service层直接使用model定义的结构体呢？因为service层是重业务，其是一组业务逻辑的集合，因此需要对其返回值的稳定性进行保证。
	// 关于service层结构体的定义，对于简单场景下，可以直接使用api中定义的结构体(即接口需要返回的数据)。但是对于复杂场景下，则需要定义自己的结构体。
	// 何时service层结构体必需定义，当service层需要给多个handler层使用时，则需要定义
	CreateOrder(ctx context.Context, order *pbbootup.CreateOrderRequest) (*pbbootup.CreateOrderResponse, error)
	GetOrder(ctx context.Context, orderID string) (*pbbootup.GetOrderResponse, error)
	ListOrders(ctx context.Context, userID string) ([]*pbbootup.GetOrderListResponse, error)

	// Voucher related methods
	CreateVoucher(ctx context.Context, req *v1.CreateVoucherRequest) (*v1.CreateVoucherResponse, error)
	GetVoucher(ctx context.Context, req *v1.GetVoucherRequest) (*v1.GetVoucherResponse, error)
}

type BootupImpl struct {
	config      *conf.Config
	orderRepo   OrderRepo
	voucherRepo VoucherRepo
	userRepo    UserRepo
	tx          TxRepo
	log         tracex.ITraceX
}

func NewBootupUseCase(
	config *conf.Config, orderRepo OrderRepo, voucherRepo VoucherRepo, userRepo UserRepo, tx TxRepo, logger tracex.ITraceX) *BootupImpl {
	return &BootupImpl{
		config:      config,
		orderRepo:   orderRepo,
		voucherRepo: voucherRepo,
		userRepo:    userRepo,
		tx:          tx,
		log:         logger,
	}
}
