package account

import (
	"context"
	"testing"

	common_proto "example.com/common/protos/backend/common/v2/common_go_proto"
	user_service "example.com/common/protos/backend/user/v2/user_service_go_proto"
	user_service_mock "example.com/platform/bootup/internal/data/account/mock"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestGetUserByUserID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctx := context.Background()

		ctrl := gomock.NewController(t)

		mockUserServiceClient := user_service_mock.NewMockUserServiceClient(ctrl)
		mockUserServiceClient.EXPECT().GetUser(gomock.Any(), gomock.Any()).Return(&user_service.GetUserResponse{
			User: &common_proto.User{
				Id: 1,
			},
		}, nil)

		var account Account = &accountImpl{
			UserServiceClient: mockUserServiceClient,
		}

		_, err := account.GetUserByUserID(ctx, 1)

		assert.NoError(t, err)
	})
}
