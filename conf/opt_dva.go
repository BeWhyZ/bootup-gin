//go:build !local
// +build !local

package conf

import (
	"example.com/common/dva-go/dva"
	"example.com/platform/bootup/env/global"

	dvaenv "example.com/cc/pkg/env/dva"
)

func NewDvaClient() (dva.Client, error) {
	dvaConf := &dva.Config{App: global.AppName}
	return dva.NewClient(dvaConf, true)
}

func GetOpt() (*dvaenv.EnvOption, error) {
	var err error
	dvaClient, err := NewDvaClient()
	if err != nil {
		return nil, err
	}
	opt := dvaenv.NewDVAOpt(dvaClient)
	return &opt, nil
}
