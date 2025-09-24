package http

import (
	"net/http"

	"github.com/google/wire"
	"example.com/platform/bootup/conf"
	"example.com/platform/bootup/pkg/tracex"

	"github.com/gin-gonic/gin"
	"example.com/platform/bootup/internal/service"
)

var Provider = wire.NewSet(NewHandler)

type Handler struct {
	bootupSvc *service.BootupImpl
	config    *conf.Config
	log       tracex.ITraceX
}

func NewHandler(bootupService *service.BootupImpl, config *conf.Config, log tracex.ITraceX) *Handler {
	return &Handler{
		bootupSvc: bootupService,
		config:    config,
		log:       log,
	}
}

func (h *Handler) Ping(c *gin.Context) {
	c.String(http.StatusOK, "ok")
}
