package account

import (
	"context"
	"time"

	auth_service "example.com/common/protos/backend/auth/v2/auth_service_go_proto"
	user_service "example.com/common/protos/backend/user/v2/user_service_go_proto"
	"example.com/pkg/go-kit/errorx"
	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/pkg/http"
	"example.com/platform/bootup/util"
)

//go:generate mockgen -package account_mock --destination mock/account.go . Account
type Account interface {
	GetUserByUserID(ctx context.Context, userID uint64) (*user_service.GetUserResponse, error)
	GetUserByLoginID(ctx context.Context, loginID uint64) (*user_service.GetUserResponse, error)
	TokenAuth(ctx context.Context, token string, deviceID string) (userID uint64, loginID uint64, err error)
}

// 生成auth_service 和 user_service 的mock
//go:generate mockgen -package account_mock --destination mock/auth_service.go example.com/common/protos/backend/auth/v2/auth_service_go_proto AuthClient
//go:generate mockgen -package account_mock --destination mock/user_service.go example.com/common/protos/backend/user/v2/user_service_go_proto UserServiceClient

type accountImpl struct {
	auth_service.AuthClient
	user_service.UserServiceClient
	httpClient http.HTTPClientInterface
}

func NewLAccountImpl(config *conf.Config) Account {
	connUser, err := util.NewConn(
		config.Services.UserService.Host,
		config.Services.UserService.DialTimeoutInMsec,
		config.Services.UserService.RetryTimeoutInMsec,
		config.Services.UserService.Attempt,
	)
	if err != nil {
		panic(err)
	}
	connAUth, err := util.NewConn(
		config.Services.AuthService.Host,
		config.Services.AuthService.DialTimeoutInMsec,
		config.Services.AuthService.RetryTimeoutInMsec,
		config.Services.AuthService.Attempt,
	)
	if err != nil {
		panic(err)
	}

	return &accountImpl{
		AuthClient:        auth_service.NewAuthClient(connAUth),
		UserServiceClient: user_service.NewUserServiceClient(connUser),
		httpClient:        http.New(5 * time.Second),
	}
}

func (r *accountImpl) GetUserByUserID(ctx context.Context, userID uint64) (*user_service.GetUserResponse, error) {
	resp, err := r.UserServiceClient.GetUser(ctx, &user_service.GetUserRequest{
		Param: &user_service.GetUserRequest_UserId{
			UserId: userID,
		},
	})

	if err != nil {
		// todo: 特殊错误处理在这里(转换成自定义错误)
		return nil, errorx.Wrap(err, "GetUserByUserID failed")
	}

	return resp, nil
}

func (r *accountImpl) GetUserByLoginID(ctx context.Context, loginID uint64) (*user_service.GetUserResponse, error) {
	resp, err := r.UserServiceClient.GetUser(ctx, &user_service.GetUserRequest{
		Param: &user_service.GetUserRequest_Login{
			Login: loginID,
		},
	})

	if err != nil {
		// todo: 特殊错误处理在这里(转换成自定义错误)
		return nil, errorx.Wrap(err, "GetUserByLoginID failed")
	}

	return resp, nil
}

func (r *accountImpl) TokenAuth(ctx context.Context, token string, deviceID string) (userID uint64, loginID uint64, err error) {
	resp, err := r.AuthClient.TokenAuth(ctx, &auth_service.TokenAuthRequest{
		Token:    token,
		DeviceId: deviceID,
	})

	if err != nil {
		// todo: 特殊错误处理在这里(转换成自定义错误)
		return 0, 0, errorx.Wrap(err, "TokenAuth failed")
	}

	return resp.GetUserId(), resp.GetLogin(), nil
}
