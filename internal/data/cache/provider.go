package cache

import (
	"github.com/google/wire"
	mock_cache "example.com/platform/bootup/internal/data/cache/mock"
)

var Provider = wire.NewSet(NewCacheRepo, NewRedisClient, NewRedisKeyFunc)
var MockProvider = wire.NewSet(NewCacheRepo, mock_cache.Provider)
