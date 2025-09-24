package service

import (
	"github.com/google/wire"
)

var Provider = wire.NewSet(NewBootupUseCase)

var MockProvider = wire.NewSet(
	NewBootupUseCase,
	NewMockOrderRepo,
	wire.Bind(new(OrderRepo), new(*MockOrderRepo)),
	NewMockVoucherRepo,
	wire.Bind(new(VoucherRepo), new(*MockVoucherRepo)),
	NewMockUserRepo,
	wire.Bind(new(UserRepo), new(*MockUserRepo)),
	NewMockBootupRepo,
	wire.Bind(new(BootupRepo), new(*MockBootupRepo)),
	NewMockTxRepo,
	wire.Bind(new(TxRepo), new(*MockTxRepo)),
)
