package server

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/grpc/status"

	"github.com/spf13/cast"

	"example.com/pkg/go-kit/errorx"
	"example.com/platform/bootup/internal/data"
	"example.com/platform/bootup/internal/data/account"
	"example.com/platform/bootup/util/ictx"

	"github.com/gin-gonic/gin"

	grpc_codes "google.golang.org/grpc/codes"
	"example.com/platform/bootup/conf"
	http_handler "example.com/platform/bootup/internal/handler/http"
)

type Middleware struct {
	data   *data.Infra
	Config *conf.Config
}

func NewMiddleware(config *conf.Config) *Middleware {
	return &Middleware{
		Config: config,
	}
}

type authRequest struct {
	Token           string `form:"token" json:"token"`
	DeviceID        string `form:"deviceId" json:"deviceId"`
	SDeviceID       string `form:"sDeviceId" json:"sDeviceId"`
	AppID           string `form:"appId" json:"appId"`
	OriginalAppName string `form:"originalAppName" json:"originalAppName" `
}

func (m *Middleware) Failed(c *gin.Context, err error) {
	coder := errorx.ParseCoder(err, !m.Config.Mode.IsProd())
	c.JSON(coder.HTTPStatus(), http_handler.Response{
		Code:      coder.Code(),
		Message:   coder.String(),
		Reference: coder.Reference(),
		Data:      nil,
	})
	_ = c.Error(err)
	c.Abort()
}

func (m *Middleware) Authorization() func(c *gin.Context) {
	return func(c *gin.Context) {
		var (
			userID    uint64
			userLogin uint64
			err       error
		)

		if !m.Config.Mode.IsProd() {
			userId := c.GetHeader("userid")
			if userId != "" {
				userID = cast.ToUint64(userId)
				ctx := ictx.WithUserID(c.Request.Context(), userID)
				c.Request = c.Request.WithContext(ctx)
			}

			if userId == "" {
				userId = c.Query("userId")
				userID = cast.ToUint64(userId)
				ctx := ictx.WithUserID(c.Request.Context(), userID)
				c.Request = c.Request.WithContext(ctx)
			}
		}

		if userID == 0 {
			fourElement := FourElementParse(c)
			userID, userLogin, err = auth(c.Request.Context(), fourElement, m.data.GetAccountRepo())
			if err != nil {
				m.Failed(c, err)
				return
			}
		}
		ctx := c.Request.Context()
		ctx = ictx.WithUser(ctx, userID, userLogin)
		c.Request = c.Request.WithContext(ctx)
		c.Writer.Header().Add("X-Login", fmt.Sprint(userLogin))
		c.Next()
	}

	//}
}

// require the auth middleware first
// 检查课程权限，当前仅卡在了课程学习这里
func (m *Middleware) Middleware2() func(c *gin.Context) {
	return func(c *gin.Context) {

		c.Next()
	}
}

const (
	authHeader = "Bearer "
)

func auth(ctx context.Context, req *authRequest, accountRepo account.Account) (uint64, uint64, error) {
	if req.Token == "" {
		return 0, 0, errorx.WithCode(errorx.ErrTokenInvalid, "permission denied")
	}

	userID, loginID, err := accountRepo.TokenAuth(ctx, req.Token, req.DeviceID)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			if st.Code() == grpc_codes.Unauthenticated {
				return 0, 0, errorx.WithCode(errorx.ErrTokenInvalid, "permission denied")
			}

			return 0, 0, errorx.WithCode(errorx.ErrUnknown, "RusselV2Auth.TokenAuth,err = %v", err)
		}
	}

	ictx.WithUser(ctx, userID, loginID)

	return userID, loginID, nil
}

func FourElementParse(c *gin.Context) *authRequest {
	req := &authRequest{}

	var (
		authH = c.GetHeader("Authorization")
	)

	req.AppID = c.GetHeader("appId")
	req.DeviceID = c.GetHeader("deviceId")
	req.SDeviceID = c.GetHeader("sDeviceId")
	if strings.HasPrefix(authH, authHeader) {
		ts := strings.TrimPrefix(authH, authHeader)
		req.Token = ts
	}

	ctx := c.Request.Context()
	// token
	ctx = ictx.WithToken(ctx, req.Token)
	// device
	ctx = ictx.WithDevice(ctx, req.DeviceID)
	// sdevice
	ctx = ictx.WithSDevice(ctx, req.SDeviceID)
	// appId
	if len(req.OriginalAppName) != 0 {
		req.AppID = req.OriginalAppName
	}
	ctx = ictx.WithAppID(ctx, req.AppID)
	c.Request = c.Request.WithContext(ctx)
	return req
}
