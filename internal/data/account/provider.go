package account

import (
	"github.com/google/wire"
	account_mock "example.com/platform/bootup/internal/data/account/mock"
)

var Provider = wire.NewSet(NewLAccountImpl)

var MockProvider = wire.NewSet(account_mock.NewMockAccount, wire.Bind(new(Account), new(*account_mock.MockAccount)))
