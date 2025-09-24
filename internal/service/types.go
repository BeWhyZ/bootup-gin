package service

import v1 "example.com/platform/bootup/api/order/service/v1"

type Order struct {
	Amount      int64
	UserID      uint64
	OrderNumber string
}

func (o *Order) IntoOrderNumber() *v1.OrderNumber {
	return &v1.OrderNumber{
		OrderNumber: o.OrderNumber,
		Amount:      o.Amount,
	}
}
