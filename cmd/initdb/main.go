package main

import (
	"fmt"
	"gin_scaffold/internal/config"
	"gin_scaffold/internal/database"
	"gin_scaffold/internal/logger"
	"os"
	// "salesaiagent/internal/repository/mysql"

	"go.uber.org/zap"
)

func main() {
	fmt.Println("=== 数据库初始化工具 ===")

	// 1. 加载配置
	if err := config.Init(); err != nil {
		fmt.Printf("加载配置失败: %v\n", err)
		os.Exit(1)
	}

	// 2. 初始化日志
	if err := logger.Init(config.Conf.LogConfig); err != nil {
		fmt.Printf("初始化日志失败: %v\n", err)
		os.Exit(1)
	}
	defer zap.L().Sync()

	// 3. 执行数据库初始化
	fmt.Println("\n开始初始化数据库...")
	if err := initDatabase(); err != nil {
		zap.L().Fatal("数据库初始化失败", zap.Error(err))
	}

	fmt.Println("\n✓ 数据库初始化完成！")
}

// initDatabase 初始化数据库
func initDatabase() error {
	// 创建临时数据库连接（不指定数据库名）
	tempDB, err := database.InitMySQLWithoutDB(config.Conf.MySQLConfig)
	if err != nil {
		return fmt.Errorf("创建临时数据库连接失败: %w", err)
	}
	defer tempDB.Close()

	zap.L().Info("连接到 MySQL 服务器成功")

	// 使用临时连接执行 schema.sql
	// fmt.Println("正在执行 schema.sql...")
	// if err := mysql.InitSchemaWithTempDBFromProjectRoot(tempDB); err != nil {
	// 	return fmt.Errorf("执行数据库初始化脚本失败: %w", err)
	// }

	// zap.L().Info("数据库和表结构创建成功")
	return nil
}
