package data

import (
	"context"

	"example.com/pkg/go-kit/errorx"
	"example.com/platform/bootup/internal/model"
	"example.com/platform/bootup/internal/service"
	"example.com/platform/bootup/pkg/tracex"
)

type userRepo struct {
	infra *Infra
	log   tracex.ITraceX
}

func NewUserRepo(infra *Infra, log tracex.ITraceX) service.UserRepo {
	return &userRepo{infra: infra, log: log}
}

func (d *userRepo) UpdateUserVoucherStatus(ctx context.Context, userID uint64, status bool) error {

	// 更新用户的优惠券过期状态
	query := d.
		infra.
		session(ctx).
		Model(&model.User{}).
		Where("user_id = ?", userID).
		Updates(map[string]any{"has_expired_voucher": status})
	if err := query.Error; err != nil {
		return errorx.Wrap(Err(err), "update user voucher status failed")
	}
	if query.RowsAffected == 0 {
		return errorx.WithCode(errorx.ErrDatabaseNoRowAffected, "user not found")
	}

	return nil
}
