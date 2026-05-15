package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateServer(cfg Config, router *gin.Engine) *http.Server {
	return &http.Server{
		Addr:         cfg.Host + ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}
}
