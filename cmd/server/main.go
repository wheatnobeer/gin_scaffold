package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"

	"gin_scaffold/internal/config"
	"gin_scaffold/internal/logger"

	"gin_scaffold/internal/router"

	"gin_scaffold/pkg/snowflake"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// @title Gi
// @version v0.1.0
// @description AI赋能后端API
// @termsOfService http://swagger.io/terms/

// @contact.name 陈望龙
// @contact.url https://www.yiwang.info/
// @contact.email null

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host 125.122.32.117:8081

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

func main() {
	// 1. 加载配置
	if err := config.Init(); err != nil {
		fmt.Printf("init settings failed, err:%v\n", err)
		return
	}
	// 2. 初始化日志
	if err := logger.Init(config.Conf.LogConfig); err != nil {
		fmt.Printf("init logger failed, err:%v\n", err)
		return
	}
	defer zap.L().Sync()
	zap.L().Debug("logger init success...")

	// 初始化 Snowflake（如果配置了）
	if config.Conf.StartTime != "" && config.Conf.MachineId != 0 {
		if err := snowflake.Init(config.Conf.StartTime, config.Conf.MachineId); err != nil {
			zap.L().Error("Init Snowflake filed:", zap.Error(err))
		} else {
			zap.L().Debug("Init Snowflake success.")
		}
	}

	//// 3. 初始化MySQL连接
	//if err := database.InitMySQL(config.Conf.MySQLConfig); err != nil {
	//	fmt.Printf("init mysql failed, err:%v\n", err)
	//	return
	//}
	//defer database.CloseMySQL()
	//
	//// 4. 初始化Redis连接
	//if err := database.InitRedis(config.Conf.RedisConfig); err != nil {
	//	fmt.Printf("init redis failed, err:%v\n", err)
	//	return
	//}
	//defer database.CloseRedis()

	// 8. 注册路由
	r := router.Setup(config.Conf.Mode)
	// 9. 启动服务（优雅关机）
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", config.Conf.Port),
		Handler: r,
	}

	go func() {
		// 开启一个goroutine启动服务
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// 等待中断信号来优雅地关闭服务器，为关闭服务器操作设置一个5秒的超时
	quit := make(chan os.Signal, 1) // 创建一个接收信号的通道
	// kill 默认会发送 syscall.SIGTERM 信号
	// kill -2 发送 syscall.SIGINT 信号，我们常用的Ctrl+C就是触发系统SIGINT信号
	// kill -9 发送 syscall.SIGKILL 信号，但是不能被捕获，所以不需要添加它
	// signal.Notify把收到的 syscall.SIGINT或syscall.SIGTERM 信号转发给quit
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // 此处不会阻塞
	<-quit                                               // 阻塞在此，当接收到上述两种信号时才会往下执行
	zap.L().Info("Shutdown Server ...")
	// 创建一个5秒超时的context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// 5秒内优雅关闭服务（将未处理完的请求处理完再关闭服务），超过5秒就超时退出
	if err := srv.Shutdown(ctx); err != nil {
		zap.L().Fatal("Server Shutdown", zap.Error(err))
	}

	zap.L().Info("Server exiting")
}
