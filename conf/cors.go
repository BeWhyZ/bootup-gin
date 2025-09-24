package conf

import (
	"example.com/cc/pkg/httputil"

	"github.com/gin-contrib/cors"
)

func NewCorsConfig(cfg *Config) cors.Config {
	config := cors.DefaultConfig()
	config.AllowAllOrigins = false
	for _, domain := range cfg.HTTP.AllowOriginsDomains {
		if domain == "*" {
			config.AllowAllOrigins = true
			break
		}
	}
	if !config.AllowAllOrigins {
		config.AllowOriginFunc = httputil.FilterOriginDomain(cfg.HTTP.AllowOriginsDomains)
	}

	config.AllowHeaders = cfg.HTTP.AllowHeaders
	config.AllowMethods = cfg.HTTP.AllowMethods
	config.AllowCredentials = true
	config.ExposeHeaders = cfg.HTTP.ExposeHeaders

	return config
}
