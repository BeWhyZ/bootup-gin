package cache

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDashboard(t *testing.T) {
	ctx := context.Background()
	userID := uint64(123)
	testData := []byte("test dashboard data")

	// 测试 GetDashboard
	t.Run("GetDashboard", func(t *testing.T) {
		cacheRepo, cleanup := InitializeTestCacheRepo()
		defer cleanup()

		// 测试获取不存在的缓存
		data, err := cacheRepo.GetDashboard(ctx, userID)
		assert.NoError(t, err)
		assert.Nil(t, data)
	})

	// 测试 SetDashboard
	t.Run("SetDashboard", func(t *testing.T) {
		cacheRepo, cleanup := InitializeTestCacheRepo()
		defer cleanup()

		err := cacheRepo.SetDashboard(ctx, userID, testData)
		assert.NoError(t, err)
	})

	// 测试 ClearDashboardCache
	t.Run("ClearDashboardCache", func(t *testing.T) {
		cacheRepo, cleanup := InitializeTestCacheRepo()
		defer cleanup()

		// 清除缓存
		err := cacheRepo.ClearDashboardCache(ctx, userID)
		assert.NoError(t, err)
	})
}
