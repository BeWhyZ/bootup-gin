//go:build wireinject
// +build wireinject

package data

import (
	"testing"

	"github.com/google/wire"
	"go.uber.org/mock/gomock"
)

func InitializeTestDataRepo(t *testing.T, ctl *gomock.Controller, fixtureDirs ...string) (*mockRepo, func()) {
	wire.Build(
		MockProvider,
	)
	return &mockRepo{}, func() {}
}
