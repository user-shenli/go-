package model

import (
	"time"
)

// 任务类型
const (
	TaskTypeCron      = "cron"      // 定时任务
	TaskTypeDelay     = "delay"     // 延时任务
	TaskTypeImmediate = "immediate" // 即时任务
)

// 任务状态
const (
	TaskStatusPending   = "pending"   // 待执行
	TaskStatusRunning   = "running"   // 执行中
	TaskStatusPaused    = "paused"    // 暂停
	TaskStatusCompleted = "completed" // 已完成
	TaskStatusFailed    = "failed"    // 失败
)

// 执行状态
const (
	ExecutionStatusSuccess = "success" // 成功
	ExecutionStatusFailed  = "failed"  // 失败
	ExecutionStatusTimeout = "timeout" // 超时
)

// Task 任务模型
type Task struct {
	ID            uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TaskID        string     `gorm:"type:varchar(64);uniqueIndex;not null" json:"task_id"`
	Name          string     `gorm:"type:varchar(255);not null" json:"name"`
	Type          string     `gorm:"type:varchar(32);not null;index" json:"type"`
	CronExpr      string     `gorm:"type:varchar(128)" json:"cron_expr,omitempty"`
	DelaySeconds  int        `gorm:"default:0" json:"delay_seconds"`
	Params        string     `gorm:"type:text" json:"params,omitempty"`
	Status        string     `gorm:"type:varchar(32);not null;default:pending;index" json:"status"`
	RetryCount    int        `gorm:"default:0" json:"retry_count"`
	MaxRetry      int        `gorm:"default:3" json:"max_retry"`
	Priority      int        `gorm:"default:0" json:"priority"`
	Timeout       int        `gorm:"default:300" json:"timeout"`
	ExecutedNode  string     `gorm:"type:varchar(128)" json:"executed_node,omitempty"`
	CreatedAt     time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	NextRunTime   *time.Time `gorm:"index" json:"next_run_time,omitempty"`
}

func (Task) TableName() string {
	return "tasks"
}

// TaskLog 任务执行日志
type TaskLog struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	TaskID      string    `gorm:"type:varchar(64);not null;index" json:"task_id"`
	ExecutionID string    `gorm:"type:varchar(64);not null;index" json:"execution_id"`
	NodeID      string    `gorm:"type:varchar(128);not null" json:"node_id"`
	Status      string    `gorm:"type:varchar(32);not null;index" json:"status"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	DurationMs  int64     `gorm:"default:0" json:"duration_ms"`
	ErrorMsg    string    `gorm:"type:text" json:"error_msg,omitempty"`
	RetryCount  int       `gorm:"default:0" json:"retry_count"`
	CreatedAt   time.Time `gorm:"autoCreateTime;index" json:"created_at"`
}

func (TaskLog) TableName() string {
	return "task_logs"
}

// TaskDependency 任务依赖关系
type TaskDependency struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	ParentTaskID string    `gorm:"type:varchar(64);not null;index:idx_parent" json:"parent_task_id"`
	ChildTaskID  string    `gorm:"type:varchar(64);not null;index:idx_child" json:"child_task_id"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (TaskDependency) TableName() string {
	return "task_dependencies"
}

// DeadLetterQueue 死信队列
type DeadLetterQueue struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	TaskID      string    `gorm:"type:varchar(64);not null;index" json:"task_id"`
	ExecutionID string    `gorm:"type:varchar(64);not null" json:"execution_id"`
	ErrorMsg    string    `gorm:"type:text" json:"error_msg"`
	RetryCount  int       `gorm:"default:0" json:"retry_count"`
	TaskData    string    `gorm:"type:text" json:"task_data"`
	CreatedAt   time.Time `gorm:"autoCreateTime;index" json:"created_at"`
}

func (DeadLetterQueue) TableName() string {
	return "dead_letter_queue"
}

// NodeHeartbeat 节点心跳
type NodeHeartbeat struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	NodeID        string    `gorm:"type:varchar(128);uniqueIndex;not null" json:"node_id"`
	IP            string    `gorm:"type:varchar(64);not null" json:"ip"`
	Status        string    `gorm:"type:varchar(32);not null;default:active;index" json:"status"`
	IsLeader      bool      `gorm:"default:0" json:"is_leader"`
	LastHeartbeat time.Time `gorm:"autoUpdateTime;index" json:"last_heartbeat"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (NodeHeartbeat) TableName() string {
	return "node_heartbeat"
}
