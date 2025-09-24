package http

import (
	pbbootup "example.com/common/protos/platform/bootup/bootup_go_proto"
	"example.com/pkg/go-kit/errorx"

	"github.com/gin-gonic/gin"
)

func (h *Handler) CreateOrder(c *gin.Context) {
	request := &pbbootup.CreateOrderRequest{}
	if err := c.ShouldBindJSON(request); err != nil {
		h.BindError(c, err)
		return
	}

	ctx := c.Request.Context()
	// _, ok := ictx.UserID(ctx)
	// if !ok {
	// 	err := errorx.WithCode(errorx.ErrPermissionDenied, "no user id")
	// 	h.WriteResponse(c, err, nil)
	// 	return
	// }

	resp, err := h.bootupSvc.CreateOrder(ctx, request)
	if err != nil {
		h.WriteResponse(c, err, nil)
		return
	}

	h.WriteResponse(c, nil, resp)
}

func (h *Handler) GetOrder(c *gin.Context) {
	orderID := c.Param("id")
	if orderID == "" {
		err := errorx.WithCode(errorx.ErrBind, "order id is required")
		h.WriteResponse(c, err, nil)
		return
	}

	ctx := c.Request.Context()
	h.log.WithField("order_id", orderID).Info("收到获取订单请求")
	h.log.WithContext(ctx).Infof("收到获取订单请求：%s", orderID)
	result, err := h.bootupSvc.GetOrder(ctx, orderID)
	if err != nil {
		h.WriteResponse(c, err, nil)
		return
	}
	h.log.WithField("user_id", 1234).Info("收到获取订单请求")
	h.log.WithContext(ctx).Infof("获取订单成功：%s", orderID)

	h.WriteResponse(c, nil, result)
}
