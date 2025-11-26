package enum

// Task 状态常量
const (
	TaskWaiting = "0" // 排队中
	TaskAsr     = "1" // ASR转写中
	TaskAi      = "2" // AI分析中
	TaskDone    = "3" // 已完成
	TaskRedo    = "4" // 重跑排队中
	TaskFail    = "5" // 错误
)
