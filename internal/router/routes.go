package router

import (
	"gin_scaffold/internal/config"
	"gin_scaffold/internal/logger"
	"gin_scaffold/internal/middleware"
	"net/http"

	_ "gin_scaffold/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	gs "github.com/swaggo/gin-swagger"
)

func Setup(mode string) *gin.Engine {
	if mode == gin.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	// 日志和qpi文档
	r.Use(logger.GinLogger(), logger.GinRecovery(true))
	r.Use(middleware.CORSMiddleware())
	r.GET("/swagger/*any", gs.WrapHandler(swaggerFiles.Handler))

	r.GET("/version", func(c *gin.Context) {
		c.String(http.StatusOK, config.Conf.Version)
	})
	// 供智能体使用的api

	v1 := r.Group("/api/v1")
	v1.Use(middleware.JWTAuthMiddleware())

	{

	}

	return r
}
