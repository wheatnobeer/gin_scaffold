package database

import (
	"fmt"
	"salesaiagent/internal/config"

	"github.com/go-redis/redis"
)

// 声明一个全局的rdb变量
var rdb *redis.Client

// GetRedis 获取 Redis 连接实例
func GetRedis() *redis.Client {
	return rdb
}

// InitRedis 初始化 Redis 连接
func InitRedis(cfg *config.RedisConfig) (err error) {
	rdb = redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d",
			cfg.Host,
			cfg.Port,
		),
		Password: cfg.Password, // no password set
		DB:       cfg.DB,       // use default DB
		PoolSize: cfg.PoolSize,
	})

	_, err = rdb.Ping().Result()
	return
}

// CloseRedis 关闭 Redis 连接
func CloseRedis() {
	_ = rdb.Close()
}
