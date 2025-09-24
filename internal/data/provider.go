package data

import (
	"github.com/google/wire"
	"example.com/platform/bootup/internal/data/account"
	"example.com/platform/bootup/internal/data/cache"
	"example.com/platform/bootup/internal/data/db"
	"example.com/platform/bootup/internal/service"
	"example.com/platform/bootup/pkg/tracex"
)

var Provider = wire.NewSet(cache.Provider, db.Provider, account.Provider, NewInfra, NewOrderRepo, NewVoucherRepo, NewUserRepo, NewTxRepo)

// mock

type mockRepo struct {
	orderRepo service.OrderRepo
}

func NewMockRepo(orderRepo service.OrderRepo) *mockRepo {
	return &mockRepo{orderRepo: orderRepo}
}

var MockProvider = wire.NewSet(cache.MockProvider, db.MockProvider, account.MockProvider, NewInfra, NewMockRepo, NewOrderRepo, NewVoucherRepo, NewUserRepo, tracex.NewLogger, NewTxRepo)
