package model

import (
	v1 "example.com/platform/bootup/api/order/service/v1"
	"example.com/platform/bootup/internal/model/gen"
)

type Order struct {
	gen.Order
	ItemIds Slice[uint64]
}

type Voucher struct {
	gen.Voucher
	Status v1.VoucherStatus_Enum `gorm:"column:status;type:tinyint(4);not null;comment:优惠券状态: 0-不可用，1: 可用， 2:已使用，3:已过期" json:"status"` // 优惠券状态: 0-不可用，1: 可用， 2:已使用，3:已过期
}

type User struct {
	gen.User
}
