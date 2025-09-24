//go:build local
// +build local

package conf

import (
	"io/ioutil"

	dvaenv "example.com/cc/pkg/env/dva"
)

func GetOpt() (*dvaenv.EnvOption, error) {
	return &dvaenv.EnvOption{
		Tag:     "dva",
		GetImpl: &StaticGetter{},
	}, nil
}

type StaticGetter struct{}

func (s *StaticGetter) Get(key string) (string, error) {
	d, err := ioutil.ReadFile(key)
	if err != nil {
		return "", err
	}
	return string(d), nil
}
