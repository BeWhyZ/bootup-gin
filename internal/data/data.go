package data

import (
	"context"

	"gorm.io/gorm"
	"example.com/platform/bootup/internal/data/account"
	"example.com/platform/bootup/internal/data/cache"
	"example.com/platform/bootup/internal/service"
)

// all the clients that are shared by the data layer
// infra负责所有的client初始化，以及提供mock的infra统一入口
// TODO: 优化logger，使其抽象使用当前是在各个地方直接导入logrus然后来进行日志打印，有一些问题，期望是均用log来进行日志打印 at 2025-09-19 15:42:58
type Infra struct {
	db    *gorm.DB
	cache *cache.Client

	// and other grpc clients, rpc这全部使用了接口的形式
	accountCli account.Account
}

func NewInfra(db *gorm.DB, cache *cache.Client, accountClient account.Account) *Infra {
	return &Infra{
		db:         db,
		cache:      cache,
		accountCli: accountClient,
	}
}

type sessionKey struct{}

func (l *Infra) Transaction(ctx context.Context, fn func(ctx context.Context) error) error {
	_, ok := ctx.Value(sessionKey{}).(*gorm.DB)
	if ok {
		return fn(ctx)
	}
	return l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ctx = context.WithValue(ctx, sessionKey{}, tx)
		return fn(ctx)
	})
}

func (l *Infra) session(ctx context.Context) *gorm.DB {
	tx, ok := ctx.Value(sessionKey{}).(*gorm.DB)
	if ok {
		return tx
	}

	return l.db.WithContext(ctx)
}

func (l *Infra) GetAccountRepo() account.Account {
	return l.accountCli
}

type txRepo struct {
	infra *Infra
}

func NewTxRepo(infra *Infra) service.TxRepo {
	return &txRepo{infra: infra}
}

func (d *txRepo) Transaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return d.infra.Transaction(ctx, fn)
}
