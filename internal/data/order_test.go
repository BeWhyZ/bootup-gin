package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"example.com/platform/bootup/internal/model"
	"example.com/platform/bootup/internal/model/gen"
)

func TestCreateOrder(t *testing.T) {

	t.Run("success", func(t *testing.T) {
		ctx := context.Background()
		data, cleanup := InitializeTestDataRepo(t, nil)
		defer cleanup()

		err := data.orderRepo.CreateOrder(ctx, &model.Order{
			Order: gen.Order{
				ID:     1,
				UserID: 1,
				Amount: 100,
				Status: "pending",
			},
			ItemIds: []uint64{1, 2, 3},
		})

		assert.NoError(t, err)
	})
}
