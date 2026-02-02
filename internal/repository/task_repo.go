package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"task-scheduler/internal/model"
)

type TaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

// CreateTask 创建任务
func (r *TaskRepository) CreateTask(ctx context.Context, task *model.Task) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// GetTask 获取任务
func (r *TaskRepository) GetTask(ctx context.Context, taskID string) (*model.Task, error) {
	var task model.Task
	err := r.db.WithContext(ctx).Where("task_id = ?", taskID).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// UpdateTask 更新任务
func (r *TaskRepository) UpdateTask(ctx context.Context, task *model.Task) error {
	return r.db.WithContext(ctx).Save(task).Error
}

// UpdateTaskStatus 更新任务状态
func (r *TaskRepository) UpdateTaskStatus(ctx context.Context, taskID, status string) error {
	return r.db.WithContext(ctx).Model(&model.Task{}).
		Where("task_id = ?", taskID).
		Update("status", status).Error
}

// DeleteTask 删除任务
func (r *TaskRepository) DeleteTask(ctx context.Context, taskID string) error {
	return r.db.WithContext(ctx).Where("task_id = ?", taskID).Delete(&model.Task{}).Error
}

// ListPendingTasks 获取待执行的任务
func (r *TaskRepository) ListPendingTasks(ctx context.Context, limit int) ([]*model.Task, error) {
	var tasks []*model.Task
	err := r.db.WithContext(ctx).
		Where("status = ? AND (next_run_time IS NULL OR next_run_time <= ?)",
			model.TaskStatusPending, time.Now()).
		Order("priority DESC, created_at ASC").
		Limit(limit).
		Find(&tasks).Error
	return tasks, err
}

// IncrementRetryCount 增加重试次数
func (r *TaskRepository) IncrementRetryCount(ctx context.Context, taskID string) error {
	return r.db.WithContext(ctx).Model(&model.Task{}).
		Where("task_id = ?", taskID).
		UpdateColumn("retry_count", gorm.Expr("retry_count + 1")).Error
}

// CreateTaskLog 创建任务执行日志
func (r *TaskRepository) CreateTaskLog(ctx context.Context, log *model.TaskLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

// GetTaskLogs 获取任务执行日志
func (r *TaskRepository) GetTaskLogs(ctx context.Context, taskID string, limit int) ([]*model.TaskLog, error) {
	var logs []*model.TaskLog
	err := r.db.WithContext(ctx).
		Where("task_id = ?", taskID).
		Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error
	return logs, err
}

// CreateDeadLetter 创建死信记录
func (r *TaskRepository) CreateDeadLetter(ctx context.Context, dlq *model.DeadLetterQueue) error {
	return r.db.WithContext(ctx).Create(dlq).Error
}

// CreateDependency 创建任务依赖
func (r *TaskRepository) CreateDependency(ctx context.Context, dep *model.TaskDependency) error {
	return r.db.WithContext(ctx).Create(dep).Error
}

// GetChildTasks 获取子任务列表
func (r *TaskRepository) GetChildTasks(ctx context.Context, parentTaskID string) ([]*model.Task, error) {
	var tasks []*model.Task
	err := r.db.WithContext(ctx).
		Table("tasks").
		Joins("INNER JOIN task_dependencies ON tasks.task_id = task_dependencies.child_task_id").
		Where("task_dependencies.parent_task_id = ?", parentTaskID).
		Find(&tasks).Error
	return tasks, err
}

// GetParentTasks 获取父任务列表
func (r *TaskRepository) GetParentTasks(ctx context.Context, childTaskID string) ([]*model.Task, error) {
	var tasks []*model.Task
	err := r.db.WithContext(ctx).
		Table("tasks").
		Joins("INNER JOIN task_dependencies ON tasks.task_id = task_dependencies.parent_task_id").
		Where("task_dependencies.child_task_id = ?", childTaskID).
		Find(&tasks).Error
	return tasks, err
}

// UpsertHeartbeat 更新或插入心跳记录
func (r *TaskRepository) UpsertHeartbeat(ctx context.Context, hb *model.NodeHeartbeat) error {
	return r.db.WithContext(ctx).
		Where("node_id = ?", hb.NodeID).
		Assign(map[string]interface{}{
			"ip":             hb.IP,
			"status":         hb.Status,
			"is_leader":      hb.IsLeader,
			"last_heartbeat": hb.LastHeartbeat,
		}).
		FirstOrCreate(hb).Error
}

// GetActiveNodes 获取活跃节点
func (r *TaskRepository) GetActiveNodes(ctx context.Context, timeout time.Duration) ([]*model.NodeHeartbeat, error) {
	var nodes []*model.NodeHeartbeat
	err := r.db.WithContext(ctx).
		Where("status = ? AND last_heartbeat > ?", "active", time.Now().Add(-timeout)).
		Find(&nodes).Error
	return nodes, err
}

// GetLeader 获取Leader节点
func (r *TaskRepository) GetLeader(ctx context.Context) (*model.NodeHeartbeat, error) {
	var node model.NodeHeartbeat
	err := r.db.WithContext(ctx).
		Where("is_leader = ?", true).
		First(&node).Error
	if err != nil {
		return nil, err
	}
	return &node, nil
}

// SetLeader 设置Leader节点
func (r *TaskRepository) SetLeader(ctx context.Context, nodeID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 清除所有节点的Leader标记
		if err := tx.Model(&model.NodeHeartbeat{}).Update("is_leader", false).Error; err != nil {
			return err
		}
		// 设置新的Leader
		return tx.Model(&model.NodeHeartbeat{}).
			Where("node_id = ?", nodeID).
			Update("is_leader", true).Error
	})
}

// ListTasks 获取任务列表（支持分页和筛选）
func (r *TaskRepository) ListTasks(ctx context.Context, status string, page, pageSize int) ([]*model.Task, int64, error) {
	var tasks []*model.Task
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Task{})

	// 按状态筛选
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&tasks).Error

	return tasks, total, err
}

// GetTaskStatistics 获取任务统计信息
func (r *TaskRepository) GetTaskStatistics(ctx context.Context, startTime, endTime time.Time) (map[string]interface{}, error) {
	var result struct {
		TotalTasks    int64
		SuccessTasks  int64
		FailedTasks   int64
		TimeoutTasks  int64
		AvgDurationMs float64
	}

	// 总任务数
	r.db.WithContext(ctx).Model(&model.TaskLog{}).
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Count(&result.TotalTasks)

	// 成功任务数
	r.db.WithContext(ctx).Model(&model.TaskLog{}).
		Where("status = ? AND created_at BETWEEN ? AND ?", model.ExecutionStatusSuccess, startTime, endTime).
		Count(&result.SuccessTasks)

	// 失败任务数
	r.db.WithContext(ctx).Model(&model.TaskLog{}).
		Where("status = ? AND created_at BETWEEN ? AND ?", model.ExecutionStatusFailed, startTime, endTime).
		Count(&result.FailedTasks)

	// 超时任务数
	r.db.WithContext(ctx).Model(&model.TaskLog{}).
		Where("status = ? AND created_at BETWEEN ? AND ?", model.ExecutionStatusTimeout, startTime, endTime).
		Count(&result.TimeoutTasks)

	// 平均执行时长
	r.db.WithContext(ctx).Model(&model.TaskLog{}).
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Select("AVG(duration_ms)").
		Scan(&result.AvgDurationMs)

	successRate := float64(0)
	if result.TotalTasks > 0 {
		successRate = float64(result.SuccessTasks) / float64(result.TotalTasks) * 100
	}

	return map[string]interface{}{
		"total_tasks":     result.TotalTasks,
		"success_tasks":   result.SuccessTasks,
		"failed_tasks":    result.FailedTasks,
		"timeout_tasks":   result.TimeoutTasks,
		"success_rate":    fmt.Sprintf("%.2f%%", successRate),
		"avg_duration_ms": result.AvgDurationMs,
	}, nil
}
