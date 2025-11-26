package database

import (
	"fmt"
	"salesaiagent/internal/config"

	"go.uber.org/zap"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

var db *sqlx.DB

// GetDB 获取数据库连接实例
func GetDB() *sqlx.DB {
	return db
}

// InitMySQLWithoutDB 不指定数据库连接到 MySQL 服务器
// 用于执行创建数据库的操作
func InitMySQLWithoutDB(cfg *config.MySQLConfig) (*sqlx.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&parseTime=True&loc=Asia%%2FShanghai&multiStatements=true",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
	)

	tempDB, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		zap.L().Error("connect MySQL server failed", zap.Error(err))
		return nil, err
	}

	// 设置时区为东八区
	_, err = tempDB.Exec("SET time_zone = '+08:00'")
	if err != nil {
		zap.L().Error("set timezone failed", zap.Error(err))
		return nil, err
	}

	return tempDB, nil
}

// InitMySQL 初始化 MySQL 连接
func InitMySQL(cfg *config.MySQLConfig) (err error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Asia%%2FShanghai&multiStatements=true",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DbName,
	)
	// 也可以使用MustConnect连接不成功就panic
	db, err = sqlx.Connect("mysql", dsn)
	if err != nil {
		zap.L().Error("connect DB failed", zap.Error(err))
		return
	}
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)

	// 设置时区为东八区
	_, err = db.Exec("SET time_zone = '+08:00'")
	if err != nil {
		zap.L().Error("set timezone failed", zap.Error(err))
		return
	}
	zap.L().Info("MySQL timezone set to +08:00")

	return
}

// CloseMySQL 关闭 MySQL 连接
func CloseMySQL() {
	_ = db.Close()
}
