package grpc

import (
	"context"

	"github.com/google/wire"
	v1 "example.com/platform/bootup/api/order/service/v1"
	"example.com/platform/bootup/internal/service"
)

var Provider = wire.NewSet(NewOrder)

type Order struct {
	// the grpc server 直接继承
	// grpc.Server
	v1.UnimplementedOrderServiceServer

	orderSvc *service.BootupImpl
}

func NewOrder(orderSvc *service.BootupImpl) *Order {
	return &Order{orderSvc: orderSvc}
}

func (m *Order) GetOrderNumber(ctx context.Context, req *v1.GetOrderNumberRequest) (*v1.GetOrderNumberResponse, error) {
	return m.orderSvc.GetOrderNumber(ctx, req)
}
