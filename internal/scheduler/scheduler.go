package scheduler

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/robfig/cron/v3"
	"task-scheduler/internal/config"
	"task-scheduler/internal/dag"
	"task-scheduler/internal/executor"
	"task-scheduler/internal/model"
	"task-scheduler/internal/repository"
	"task-scheduler/internal/retry"
	"task-scheduler/internal/worker"
)

// Scheduler 任务调度器
type Scheduler struct {
	cfg             *config.Config
	repo            *repository.TaskRepository
	redisClient     *redis.Client
	workerPool      *worker.WorkerPool
	executor        *executor.TaskExecutor
	dag             *dag.DAG
	retryStrategy   *retry.RetryStrategy
	heartbeat       *HeartbeatManager
	leaderElection  *LeaderElection
	nodeID          string
	cronScheduler   *cron.Cron
	ctx             context.Context
	cancel          context.CancelFunc
}

// NewScheduler 创建调度器
func NewScheduler(
	cfg *config.Config,
	repo *repository.TaskRepository,
	redisClient *redis.Client,
	workerPool *worker.WorkerPool,
	nodeID string,
) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())

	retryStrategy := retry.NewRetryStrategy(&cfg.Retry)
	dagManager := dag.NewDAG(repo)
	exec := executor.NewTaskExecutor(repo, retryStrategy, dagManager, nodeID)

	heartbeat := NewHeartbeatManager(&cfg.Scheduler, repo, nodeID)
	leaderElection := NewLeaderElection(&cfg.Scheduler, repo, redisClient, nodeID)

	return &Scheduler{
		cfg:            cfg,
		repo:           repo,
		redisClient:    redisClient,
		workerPool:     workerPool,
		executor:       exec,
		dag:            dagManager,
		retryStrategy:  retryStrategy,
		heartbeat:      heartbeat,
		leaderElection: leaderElection,
		nodeID:         nodeID,
		cronScheduler:  cron.New(cron.WithSeconds()),
		ctx:            ctx,
		cancel:         cancel,
	}
}

// Start 启动调度器
func (s *Scheduler) Start() error {
	fmt.Println("========================================")
	fmt.Printf("🚀 Starting Task Scheduler (Node: %s)\n", s.nodeID)
	fmt.Println("========================================")

	// 启动 Worker 池
	s.workerPool.Start()

	// 启动心跳
	go s.heartbeat.Start()

	// 启动 Leader 选举
	go s.leaderElection.Start()

	// 启动 Cron 调度器
	s.cronScheduler.Start()

	// 启动任务扫描
	go s.scanAndDispatchTasks()

	// 启动定时任务调度
	go s.scheduleCronTasks()

	fmt.Println("✓ Scheduler started successfully")

	return nil
}

// scanAndDispatchTasks 扫描并分发任务
func (s *Scheduler) scanAndDispatchTasks() {
	ticker := time.NewTicker(time.Duration(s.cfg.Scheduler.ScanInterval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// 只有 Leader 节点才执行任务扫描
			if !s.leaderElection.IsLeader() {
				continue
			}

			s.dispatchPendingTasks()

		case <-s.ctx.Done():
			fmt.Println("Task scanner stopped")
			return
		}
	}
}

// dispatchPendingTasks 分发待执行任务
func (s *Scheduler) dispatchPendingTasks() {
	ctx := context.Background()

	// 获取待执行的任务
	tasks, err := s.repo.ListPendingTasks(ctx, 100)
	if err != nil {
		fmt.Printf("Failed to list pending tasks: %v\n", err)
		return
	}

	for _, task := range tasks {
		// 检查 DAG 依赖
		canExec, err := s.dag.CanExecute(ctx, task.TaskID)
		if err != nil {
			fmt.Printf("Failed to check DAG for task %s: %v\n", task.TaskID, err)
			continue
		}

		if !canExec {
			fmt.Printf("Task %s cannot execute: waiting for dependencies\n", task.TaskID)
			continue
		}

		// 尝试获取分布式锁
		if !s.acquireTaskLock(task.TaskID) {
			continue
		}

		// 提交到 Worker 池
		taskCopy := task
		job := &TaskJob{
			task:     taskCopy,
			executor: s.executor,
			dag:      s.dag,
		}

		if err := s.workerPool.Submit(job); err != nil {
			fmt.Printf("Failed to submit task %s: %v\n", task.TaskID, err)
			s.releaseTaskLock(task.TaskID)
		} else {
			fmt.Printf("Task %s submitted to worker pool\n", task.TaskID)
		}
	}
}

// scheduleCronTasks 调度定时任务
func (s *Scheduler) scheduleCronTasks() {
	// 这里可以从数据库加载所有 Cron 任务并注册到 cron 调度器
	// 简化实现，实际应该定期从数据库同步
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if s.leaderElection.IsLeader() {
				// 同步 Cron 任务
				// 实际实现应该从数据库加载所有 cron 类型的任务
			}
		case <-s.ctx.Done():
			return
		}
	}
}

// acquireTaskLock 获取任务分布式锁
func (s *Scheduler) acquireTaskLock(taskID string) bool {
	ctx := context.Background()
	lockKey := fmt.Sprintf("task:lock:%s", taskID)
	lockExpire := time.Duration(s.cfg.Scheduler.LockExpireTime) * time.Second

	success, err := s.redisClient.SetNX(ctx, lockKey, s.nodeID, lockExpire).Result()
	if err != nil {
		fmt.Printf("Failed to acquire lock for task %s: %v\n", taskID, err)
		return false
	}

	return success
}

// releaseTaskLock 释放任务锁
func (s *Scheduler) releaseTaskLock(taskID string) {
	ctx := context.Background()
	lockKey := fmt.Sprintf("task:lock:%s", taskID)
	s.redisClient.Del(ctx, lockKey)
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	fmt.Println("Stopping scheduler...")

	s.cancel()
	s.heartbeat.Stop()
	s.leaderElection.Stop()
	s.cronScheduler.Stop()
	s.workerPool.Stop()

	fmt.Println("Scheduler stopped")
}

// TaskJob 任务执行 Job
type TaskJob struct {
	task     *model.Task
	executor *executor.TaskExecutor
	dag      *dag.DAG
}

// Execute 执行任务
func (j *TaskJob) Execute(ctx context.Context) error {
	return j.executor.Execute(ctx, j.task)
}
