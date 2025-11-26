package mq

import (
	"encoding/json"

	"go.uber.org/zap"
	"salesaiagent/pkg/kafka"
)

// TaskProducer 任务生产者
type TaskProducer struct {
	producer *kafka.Producer
	logger   *zap.Logger
}

// NewTaskProducer 创建任务生产者
func NewTaskProducer(producer *kafka.Producer, logger *zap.Logger) *TaskProducer {
	return &TaskProducer{
		producer: producer,
		logger:   logger,
	}
}

// SendASRTask 发送 ASR 任务
func (p *TaskProducer) SendASRTask(task *ASRTask) error {
	data, err := json.Marshal(task)
	if err != nil {
		p.logger.Error("序列化 ASR 任务失败", zap.Error(err))
		return err
	}

	return p.producer.SendMessage(
		TopicASRTasks,
		task.CallRecordID,
		data,
	)
}

// SendNLPTask 发送 NLP 任务
func (p *TaskProducer) SendNLPTask(task *NLPTask) error {
	data, err := json.Marshal(task)
	if err != nil {
		p.logger.Error("序列化 NLP 任务失败", zap.Error(err))
		return err
	}

	return p.producer.SendMessage(
		TopicNLPTasks,
		task.CallRecordID,
		data,
	)
}

// SendAggregationTask 发送聚合任务
func (p *TaskProducer) SendAggregationTask(task *AggregationTask) error {
	data, err := json.Marshal(task)
	if err != nil {
		p.logger.Error("序列化聚合任务失败", zap.Error(err))
		return err
	}

	return p.producer.SendMessage(
		TopicAggregationTasks,
		task.CallRecordID,
		data,
	)
}
