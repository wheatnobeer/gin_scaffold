package mq

import (
	"time"

	"go.uber.org/zap"
	"salesaiagent/internal/config"
	"salesaiagent/pkg/kafka"
)

var (
	kafkaProducer *kafka.Producer
	taskProducer  *TaskProducer
)

// GetKafkaProducer 获取 Kafka Producer 实例
func GetKafkaProducer() *kafka.Producer {
	return kafkaProducer
}

// GetTaskProducer 获取 Task Producer 实例
func GetTaskProducer() *TaskProducer {
	return taskProducer
}

// InitKafka 初始化 Kafka
func InitKafka(cfg *config.KafkaConfig) error {
	// 转换配置
	kafkaConfig := &kafka.KafkaConfig{
		Brokers:           cfg.Brokers,
		ProducerMaxRetry:  cfg.ProducerMaxRetry,
		ProducerTimeout:   time.Duration(cfg.ProducerTimeout) * time.Second,
		ConsumerGroupID:   cfg.ConsumerGroupID,
		SessionTimeout:    time.Duration(cfg.SessionTimeout) * time.Second,
		HeartbeatInterval: time.Duration(cfg.HeartbeatInterval) * time.Second,
	}

	// 创建 Kafka Producer
	producer, err := kafka.NewProducer(kafkaConfig, zap.L())
	if err != nil {
		zap.L().Error("init kafka producer failed", zap.Error(err))
		return err
	}

	kafkaProducer = producer
	taskProducer = NewTaskProducer(producer, zap.L())

	zap.L().Info("kafka init success")
	return nil
}

// CloseKafka 关闭 Kafka 连接
func CloseKafka() {
	if kafkaProducer != nil {
		kafkaProducer.Close()
	}
}

// GetKafkaConfig 获取 Kafka 配置（用于 Worker）
func GetKafkaConfig(cfg *config.KafkaConfig) *kafka.KafkaConfig {
	return &kafka.KafkaConfig{
		Brokers:           cfg.Brokers,
		ProducerMaxRetry:  cfg.ProducerMaxRetry,
		ProducerTimeout:   time.Duration(cfg.ProducerTimeout) * time.Second,
		ConsumerGroupID:   cfg.ConsumerGroupID,
		SessionTimeout:    time.Duration(cfg.SessionTimeout) * time.Second,
		HeartbeatInterval: time.Duration(cfg.HeartbeatInterval) * time.Second,
	}
}
