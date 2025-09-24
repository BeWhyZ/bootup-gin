package service

import (
	"context"

	"example.com/platform/bootup/internal/model"
)

//go:generate mockgen -package service --destination mocks.go . TxRepo,OrderRepo,VoucherRepo,UserRepo,BootupRepo
type OrderRepo interface {
	CreateOrder(ctx context.Context, order *model.Order) error
	GetOrder(ctx context.Context, orderID string) (*model.Order, error)
	GetOrderNumber(ctx context.Context, userID uint64) ([]*Order, error)
}

type VoucherRepo interface {
	CreateVoucher(ctx context.Context, voucher *model.Voucher) error
	GetVoucherByID(ctx context.Context, voucherID string) (*model.Voucher, error)
	GetUserValidVoucher(ctx context.Context, userID uint64) ([]*model.Voucher, error)
	UsingOneVoucher(ctx context.Context, voucherID uint64, orderID uint64) error
}

type UserRepo interface {
	UpdateUserVoucherStatus(ctx context.Context, userID uint64, status bool) error
}

type TxRepo interface {
	Transaction(ctx context.Context, fn func(ctx context.Context) error) error // 事务
}

type BootupRepo interface {
	FindXXByID(ctx context.Context, id uint64) (*model.Order, error)
}
