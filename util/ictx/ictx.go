package ictx

import (
	"context"
)

type keyType string

const (
	uidkey            keyType = "ctx_uid_key"
	loginkey          keyType = "ctx_login_key"
	platformKey       keyType = "ctx_platform_key"
	deviceKey         keyType = "ctx_device_key"
	sDeviceKey        keyType = "ctx_sdevice_key"
	tokenKey          keyType = "ctx_token_key"
	appIDKey          keyType = "ctx_app_id_key"
	hostNameKey       keyType = "ctx_hostname_key"
	clientIPKey       keyType = "ctx_client_ip_key"
	requestHeadersKey keyType = "ctx_request_headers_key"
)

func WithToken(parent context.Context, token string) context.Context {
	return context.WithValue(parent, tokenKey, token)
}
func Token(ctx context.Context) (string, bool) {
	token, ok := ctx.Value(tokenKey).(string)
	return token, ok
}

func WithUser(parent context.Context, uid, login uint64) context.Context {

	return context.WithValue(context.WithValue(parent, loginkey, login), uidkey, uid)
}

func WithUserID(parent context.Context, userID uint64) context.Context {
	return context.WithValue(parent, uidkey, userID)
}

func UserID(ctx context.Context) (uint64, bool) {
	uid, ok := ctx.Value(uidkey).(uint64)
	return uid, ok
}

func UserLogin(ctx context.Context) (uint64, bool) {
	login, ok := ctx.Value(loginkey).(uint64)
	return login, ok
}

func WithPlatform(parent context.Context, plt int32) context.Context {
	return context.WithValue(parent, platformKey, plt)
}
func Platform(ctx context.Context) (int32, bool) {
	plt, ok := ctx.Value(platformKey).(int32)
	return plt, ok
}

func WithDevice(parent context.Context, device string) context.Context {
	return context.WithValue(parent, deviceKey, device)
}
func Device(ctx context.Context) (string, bool) {
	device, ok := ctx.Value(deviceKey).(string)
	return device, ok
}

func WithSDevice(parent context.Context, deviceSource string) context.Context {
	return context.WithValue(parent, sDeviceKey, deviceSource)
}

func SDevice(ctx context.Context) (string, bool) {
	deviceSource, ok := ctx.Value(sDeviceKey).(string)
	return deviceSource, ok
}

func WithAppID(parent context.Context, appID string) context.Context {
	return context.WithValue(parent, appIDKey, appID)
}
