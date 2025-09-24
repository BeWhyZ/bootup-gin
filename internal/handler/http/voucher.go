package http

import (
	"github.com/gin-gonic/gin"
	"example.com/pkg/go-kit/errorx"
	v1 "example.com/platform/bootup/api/order/service/v1"
)

func (h *Handler) CreateVoucher(c *gin.Context) {
	request := &v1.CreateVoucherRequest{}
	if err := c.ShouldBindJSON(request); err != nil {
		h.WriteResponse(c, err, nil)
		return
	}

	ctx := c.Request.Context()

	result, err := h.bootupSvc.CreateVoucher(ctx, request)
	if err != nil {
		h.WriteResponse(c, err, nil)
		return
	}

	h.WriteResponse(c, nil, result)
}

func (h *Handler) GetVoucher(c *gin.Context) {
	voucherID := c.Param("id")
	if voucherID == "" {
		err := errorx.WithCode(errorx.ErrBind, "voucher id is required")
		h.WriteResponse(c, err, nil)
		return
	}

	request := &v1.GetVoucherRequest{
		VoucherId: voucherID,
	}

	ctx := c.Request.Context()

	result, err := h.bootupSvc.GetVoucher(ctx, request)
	if err != nil {
		h.WriteResponse(c, err, nil)
		return
	}

	h.WriteResponse(c, nil, result)
}
