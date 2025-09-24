package migrations

import (
	"database/sql"
	"embed"
	"github.com/sirupsen/logrus"

	"github.com/pressly/goose/v3"

	_ "github.com/go-sql-driver/mysql"
)

//go:embed *.sql
var embedMigrations embed.FS

func Migration(dsn string) {
	var db *sql.DB

	// 设置 MySQL 数据库连接信息
	var err error

	// 打开数据库连接
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		logrus.Fatalf("Failed to connect to database: %v", err)
	}

	// 检查数据库连接是否成功
	if err = db.Ping(); err != nil {
		logrus.Fatalf("Failed to ping database: %v", err)
	}

	// 设置 Goose 的迁移文件系统
	goose.SetBaseFS(embedMigrations)

	// 设置 Goose 的数据库方言为 MySQL
	if err := goose.SetDialect("mysql"); err != nil {
		logrus.Fatalf("Failed to set Goose dialect: %v", err)
	}

	// 执行 Goose 的数据库迁移
	if err := goose.Up(db, "."); err != nil {
		logrus.Fatalf("Failed to run Goose migrations: %v", err)
	}

	err = db.Close()
	if err != nil {
		logrus.Fatalf("Failed to close database: %v", err)
	}
}
