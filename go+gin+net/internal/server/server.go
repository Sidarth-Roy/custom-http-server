package server

import (
	"example.com/ginapp/internal/config"
	"github.com/gin-gonic/gin"
	"net/http"
)

func NewHTTPServer(engine *gin.Engine, cfg *config.Config) *http.Server {
	return &http.Server{
		Addr:    cfg.Port,
		Handler: engine,
	}
}
