//go:build wireinject
// +build wireinject

package cache

import "github.com/google/wire"

func InitializeTestCacheRepo() (*Client, func()) {
	wire.Build(
		MockProvider,
	)
	return &Client{}, func() {}
}
