package db_mock

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example.com/pkg/go-kit/ocgorm"

	"example.com/platform/bootup/internal/migrations"
	"example.com/platform/bootup/util"

	"gorm.io/gorm"
	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/env"
	"example.com/platform/bootup/env/global"

	"github.com/go-testfixtures/testfixtures/v3"
	"github.com/google/wire"
)

var Provider = wire.NewSet(MockDB)

func MockDB(fixtureDirs ...string) (*gorm.DB, func()) {
	env.WithConfigLoggerOpt()(&conf.Config{Mode: "development"})
	dbName := fmt.Sprintf("%s_test_%s", strings.ReplaceAll(global.AppName, "-", "_"), genSuffix())
	_, drop, err := createDatabase(getDSN(""), dbName)
	if err != nil {
		log.Fatalf("[MockDB] create database failed: %s", err)
	}

	migrations.Migration(getDSN(dbName))

	e, err := ocgorm.InitDBEngine(getDSN(dbName), true, nil)
	if err != nil {
		log.Fatalf("[MockDB] init engine failed: %s", err)
	}
	sqlDB, err := e.DB()
	if err != nil {
		log.Fatalf("[MockDB] get sql db failed: %s", err)
	}

	// 加载测试数据
	if len(fixtureDirs) > 0 {
		// 收集所有 YAML 文件的路径
		var fixtureFiles []string

		for _, dir := range fixtureDirs {
			// 遍历目录中的所有文件
			err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				// 检查文件是否是 YAML 文件
				if !info.IsDir() && (strings.HasSuffix(info.Name(), ".yml") || strings.HasSuffix(info.Name(), ".yaml")) {
					fixtureFiles = append(fixtureFiles, path)
				}
				return nil
			})
			if err != nil {
				log.Fatalf("[MockDB] walk fixture dir failed: %s", err)
			}
		}

		// 使用 testfixtures.Files 加载 YAML 文件
		fixtures, err := testfixtures.New(
			testfixtures.Database(sqlDB),
			testfixtures.Dialect("mysql"),
			testfixtures.Files(fixtureFiles...),
			testfixtures.Location(util.CSTLocation),
			// 传入所有 YAML 文件路径
		)
		if err != nil {
			log.Fatalf("[MockDB] create fixtures failed: %s", err)
		}

		if err := fixtures.Load(); err != nil {
			log.Fatalf("[MockDB] load fixtures failed: %s", err)
		}
	}

	return e, func() {
		_ = drop()
		_ = sqlDB.Close()
	}
}

func createDatabase(dsn string, name string) (e *gorm.DB, drop func() error, err error) {
	e, err = ocgorm.InitDBEngine(dsn, true, nil)
	if err != nil {
		return
	}
	e.Config.PrepareStmt = false
	e = e.Session(&gorm.Session{PrepareStmt: false, NewDB: true})
	ctx := context.Background()
	err = e.WithContext(ctx).Exec("CREATE DATABASE " + name).Error
	if err != nil {
		return
	}
	sqlDB, err := e.DB()
	if err != nil {
		return
	}
	_, err = sqlDB.Exec("USE " + name)
	if err != nil {
		return
	}
	drop = func() error {
		err := e.WithContext(ctx).Exec("DROP DATABASE " + name).Error
		if err != nil {
			return err
		}
		sqlDB, err := e.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return
}

func genSuffix() string {
	ts := time.Now().UnixNano()
	return fmt.Sprintf("%16x", ts)
}

func getDSN(name string) string {
	return fmt.Sprintf("%s:%s@tcp(%s)/%s?loc=UTC&charset=utf8mb4",
		optional(os.Getenv("DB_USERNAME"), "root"),
		optional(os.Getenv("DB_PASSWORD"), "root"),
		optional(os.Getenv("DB_ADDR"), "localhost:3306"),
		name)
}

func optional(value string, option string) string {
	if value != "" {
		return value
	}
	return option
}
