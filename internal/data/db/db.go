package db

import (
	"github.com/sirupsen/logrus"
	"example.com/pkg/go-kit/ocgorm"
	"example.com/platform/bootup/conf"
	db_mock "example.com/platform/bootup/internal/data/db/mock"

	"github.com/google/wire"
	"gorm.io/gorm"
)

var Provider = wire.NewSet(NewEngine)

var MockProvider = wire.NewSet(db_mock.Provider)

func NewEngine(config *conf.Config) *gorm.DB {
	e, err := ocgorm.InitDBEngine(config.Mysql.DSN, config.Debug(), nil)
	if err != nil {
		logrus.Fatalf("[NewEngine] init engine failed: %s", err)
	}

	return e
}
