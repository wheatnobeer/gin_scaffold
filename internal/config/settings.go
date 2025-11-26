package config

import (
	"fmt"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// Conf 全局变量，用来保存程序的所有配置信息
var Conf = new(AppConfig)

type AppConfig struct {
	Name            string `mapstructure:"name"`
	Mode            string `mapstructure:"mode"`
	Version         string `mapstructure:"version"`
	Port            int    `mapstructure:"port"`
	*LogConfig      `mapstructure:"log"`
	*MySQLConfig    `mapstructure:"mysql"`
	*RedisConfig    `mapstructure:"redis"`
	*KafkaConfig    `mapstructure:"kafka"`
	*TencentConfig  `mapstructure:"tencent"`
	*DiffyConfig    `mapstructure:"diffy"`
	*ExternalConfig `mapstructure:"external"`
	StartTime       string `mapstructure:"start_time"`
	MachineId       int64  `mapstructure:"machine_id"`
}
type TencentConfig struct {
	SecrectID   string `mapstructure:"secret_id"`
	SecretKey   string `mapstructure:"secret_key"`
	CallbackURL string `mapstructure:"callback_url"`
}
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Filename   string `mapstructure:"filename"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxAge     int    `mapstructure:"max_age"`
	MaxBackups int    `mapstructure:"max_backups"`
}

type MySQLConfig struct {
	Host         string `mapstructure:"host"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	DbName       string `mapstructure:"db_name"`
	Port         int    `mapstructure:"port"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Password string `mapstructure:"password"`
	Port     int    `mapstructure:"port"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

type DiffyConfig struct {
	ApiUrl            string `mapstructure:"api_url"`
	ApiKeySingle      string `mapstructure:"api_key_single"`
	ApiKeyAggregation string `mapstructure:"api_key_aggregation"`
}

type KafkaConfig struct {
	Brokers           []string `mapstructure:"brokers"`
	ProducerMaxRetry  int      `mapstructure:"producer_max_retry"`
	ProducerTimeout   int      `mapstructure:"producer_timeout"`
	ConsumerGroupID   string   `mapstructure:"consumer_group_id"`
	SessionTimeout    int      `mapstructure:"session_timeout"`
	HeartbeatInterval int      `mapstructure:"heartbeat_interval"`
}

// ExternalConfig 外部系统配置
type ExternalConfig struct {
	BaseURL string `mapstructure:"base_url"` // 统一的 BaseURL
	Timeout int    `mapstructure:"timeout"`  // 超时时间(秒)
	Mock    bool   `mapstructure:"mock"`     // 是否启用 Mock 模式
}

func Init() (err error) {

	viper.SetConfigFile("configs/config.yaml")
	//viper.SetConfigName("config") // 指定配置文件名称（不需要带后缀）
	//viper.SetConfigType("yaml")   // 指定配置文件类型(专用于从远程获取配置信息时指定配置文件类型的)
	//viper.AutomaticEnv() //从环境变量中获取
	viper.AddConfigPath(".")   // 指定查找配置文件的路径（这里使用相对路径）
	err = viper.ReadInConfig() // 读取配置信息
	if err != nil {
		// 读取配置信息失败
		fmt.Printf("viper.ReadInConfig() failed, err:%v\n", err)
		return
	}
	// 把读取到的配置信息反序列化到 Conf 变量中
	if err := viper.Unmarshal(Conf); err != nil {
		fmt.Printf("viper.Unmarshal failed, err:%v\n", err)
	}
	viper.WatchConfig()
	viper.OnConfigChange(func(in fsnotify.Event) {
		fmt.Println("配置文件修改了...")
		if err := viper.Unmarshal(Conf); err != nil {
			fmt.Printf("viper.Unmarshal failed, err:%v\n", err)
		}
	})
	return
}
