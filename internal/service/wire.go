//go:build wireinject
// +build wireinject

package service

import (
	"testing"

	"github.com/google/wire"
	"go.uber.org/mock/gomock"
	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/pkg/tracex"
)

func InitializeTestBootupRepo(t *testing.T, ctl *gomock.Controller, fixtureDirs ...string) (*BootupImpl, func()) {
	wire.Build(
		MockProvider,
		tracex.NewLogger,
		conf.TestConfigProvider,
	)
	return &BootupImpl{}, func() {}
}
