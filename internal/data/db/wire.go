//go:build wireinject
// +build wireinject

// 由于文件可能因构建标签被排除，这里保持原包声明不变，建议按提示在 gopls 配置中添加 "-tags=<build tag>"
package db

import (
	"github.com/google/wire"
)

func InitializeTestDBRepo(fixtureDirs ...string) (DBRepo, func()) {
	wire.Build(
		MockProvider,
	)
	return &db{}, func() {}
}
