package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"task-scheduler/internal/dag"
	"task-scheduler/internal/model"
	"task-scheduler/internal/repository"
	"task-scheduler/internal/retry"
)

// TaskExecutor 任务执行器
type TaskExecutor struct {
	repo          *repository.TaskRepository
	retryStrategy *retry.RetryStrategy
	dag           *dag.DAG
	nodeID        string
}

// NewTaskExecutor 创建任务执行器
func NewTaskExecutor(repo *repository.TaskRepository, retryStrategy *retry.RetryStrategy, dag *dag.DAG, nodeID string) *TaskExecutor {
	return &TaskExecutor{
		repo:          repo,
		retryStrategy: retryStrategy,
		dag:           dag,
		nodeID:        nodeID,
	}
}

// Execute 执行任务
func (e *TaskExecutor) Execute(ctx context.Context, task *model.Task) error {
	executionID := uuid.New().String()
	startTime := time.Now()

	fmt.Printf("▶ Executing task: %s (ID: %s, Type: %s, Node: %s)\n",
		task.Name, task.TaskID, task.Type, e.nodeID)

	// 更新任务状态为运行中
	task.Status = model.TaskStatusRunning
	task.ExecutedNode = e.nodeID
	if err := e.repo.UpdateTask(ctx, task); err != nil {
		return fmt.Errorf("update task status: %w", err)
	}

	// 执行任务（带重试）
	var execErr error
	err := e.retryStrategy.ExecuteWithRetry(ctx, task.MaxRetry, func() error {
		execErr = e.doExecute(ctx, task)
		return execErr
	})

	endTime := time.Now()
	duration := endTime.Sub(startTime).Milliseconds()

	// 创建执行日志
	taskLog := &model.TaskLog{
		TaskID:      task.TaskID,
		ExecutionID: executionID,
		NodeID:      e.nodeID,
		StartTime:   startTime,
		EndTime:     endTime,
		DurationMs:  duration,
		RetryCount:  task.RetryCount,
	}

	if err != nil {
		// 执行失败
		task.Status = model.TaskStatusFailed
		task.RetryCount++
		taskLog.Status = model.ExecutionStatusFailed
		taskLog.ErrorMsg = err.Error()

		// 如果重试次数超过最大值，加入死信队列
		if task.RetryCount >= task.MaxRetry {
			e.addToDeadLetterQueue(ctx, task, executionID, err)
		}

		fmt.Printf("✗ Task failed: %s (retries: %d/%d, error: %v)\n",
			task.TaskID, task.RetryCount, task.MaxRetry, err)
	} else {
		// 执行成功
		task.Status = model.TaskStatusCompleted
		taskLog.Status = model.ExecutionStatusSuccess

		fmt.Printf("✓ Task completed: %s (duration: %dms)\n", task.TaskID, duration)

		// 触发 DAG 子任务
		if err := e.triggerChildTasks(ctx, task.TaskID); err != nil {
			fmt.Printf("Failed to trigger child tasks for %s: %v\n", task.TaskID, err)
		}

		// 处理定时任务的下次执行时间
		if task.Type == model.TaskTypeCron {
			e.scheduleNextCronRun(ctx, task)
		}
	}

	// 更新任务状态
	if err := e.repo.UpdateTask(ctx, task); err != nil {
		return fmt.Errorf("update task: %w", err)
	}

	// 保存执行日志
	if err := e.repo.CreateTaskLog(ctx, taskLog); err != nil {
		fmt.Printf("Failed to create task log: %v\n", err)
	}

	return err
}

// doExecute 实际执行任务（这里是模拟实现）
func (e *TaskExecutor) doExecute(ctx context.Context, task *model.Task) error {
	// 模拟任务执行
	fmt.Printf("  → Running business logic for task: %s\n", task.TaskID)

	// 解析任务参数
	var params map[string]interface{}
	if task.Params != "" {
		if err := json.Unmarshal([]byte(task.Params), &params); err != nil {
			return fmt.Errorf("parse task params: %w", err)
		}
	}

	// 这里是实际的业务逻辑
	// 根据任务类型执行不同的逻辑
	switch task.Type {
	case model.TaskTypeCron:
		return e.executeCronTask(ctx, task, params)
	case model.TaskTypeDelay:
		return e.executeDelayTask(ctx, task, params)
	case model.TaskTypeImmediate:
		return e.executeImmediateTask(ctx, task, params)
	default:
		return fmt.Errorf("unknown task type: %s", task.Type)
	}
}

// executeCronTask 执行定时任务
func (e *TaskExecutor) executeCronTask(ctx context.Context, task *model.Task, params map[string]interface{}) error {
	// 模拟定时任务执行
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("  → Cron task executed: %s (cron: %s)\n", task.Name, task.CronExpr)
	return nil
}

// executeDelayTask 执行延时任务
func (e *TaskExecutor) executeDelayTask(ctx context.Context, task *model.Task, params map[string]interface{}) error {
	// 模拟延时任务执行
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("  → Delay task executed: %s (delay: %ds)\n", task.Name, task.DelaySeconds)
	return nil
}

// executeImmediateTask 执行即时任务
func (e *TaskExecutor) executeImmediateTask(ctx context.Context, task *model.Task, params map[string]interface{}) error {
	// 模拟即时任务执行
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("  → Immediate task executed: %s\n", task.Name)

	// 模拟 10% 的失败率用于测试重试机制
	// if rand.Float32() < 0.1 {
	// 	return fmt.Errorf("simulated task failure")
	// }

	return nil
}

// addToDeadLetterQueue 加入死信队列
func (e *TaskExecutor) addToDeadLetterQueue(ctx context.Context, task *model.Task, executionID string, err error) {
	taskData, _ := json.Marshal(task)
	dlq := &model.DeadLetterQueue{
		TaskID:      task.TaskID,
		ExecutionID: executionID,
		ErrorMsg:    err.Error(),
		RetryCount:  task.RetryCount,
		TaskData:    string(taskData),
	}

	if err := e.repo.CreateDeadLetter(ctx, dlq); err != nil {
		fmt.Printf("Failed to add task to dead letter queue: %v\n", err)
	} else {
		fmt.Printf("⚠ Task %s added to dead letter queue\n", task.TaskID)
	}
}

// triggerChildTasks 触发子任务
func (e *TaskExecutor) triggerChildTasks(ctx context.Context, parentTaskID string) error {
	readyTasks, err := e.dag.TriggerChildTasks(ctx, parentTaskID)
	if err != nil {
		return err
	}

	if len(readyTasks) > 0 {
		fmt.Printf("→ Triggering %d child tasks for parent %s\n", len(readyTasks), parentTaskID)
		for _, task := range readyTasks {
			// 将子任务标记为待执行
			task.Status = model.TaskStatusPending
			if err := e.repo.UpdateTask(ctx, task); err != nil {
				fmt.Printf("Failed to update child task %s: %v\n", task.TaskID, err)
			}
		}
	}

	return nil
}

// scheduleNextCronRun 安排下次定时任务执行
func (e *TaskExecutor) scheduleNextCronRun(ctx context.Context, task *model.Task) {
	// 这里应该根据 Cron 表达式计算下次执行时间
	// 简化实现，假设每小时执行一次
	nextRun := time.Now().Add(1 * time.Hour)
	task.NextRunTime = &nextRun
	task.Status = model.TaskStatusPending

	fmt.Printf("→ Cron task %s scheduled for next run at %v\n", task.TaskID, nextRun)
}
