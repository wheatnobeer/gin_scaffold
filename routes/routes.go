package routes

import (
	"gin_scaffold/controllers"
	"gin_scaffold/logger"
	"gin_scaffold/middlewares"
	"gin_scaffold/settings"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Setup(mode string) *gin.Engine {
	if mode == gin.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(logger.GinLogger(), logger.GinRecovery(true))

	r.GET("/version", func(c *gin.Context) {
		c.String(http.StatusOK, settings.Conf.Version)
	})
	v1 := r.Group("/api/v1")
	v1.POST("/signup", controllers.SignUpHandler)
	v1.Use(middlewares.JWTAuthMiddleware())
	{
		//v1.GET("./community", controllers.CommunityHandler)
		//v1.GET("./community/:id", controllers.CommunityDetailHandler)
		//v1.POST("/post", controllers.CreatePostHandler)
		//v1.GET("/post/:id", controllers.GetPostByIdHandler)
		//v1.GET("./post", controllers.GetPostListHandler)
		//v1.GET("./post2", controllers.GetPostListHandler2)
		//
		//v1.POST("/vote", controllers.PostVoteController)
	}
	return r
}
