package scheduler

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"task-scheduler/internal/config"
	"task-scheduler/internal/repository"
)

const (
	leaderLockKey = "scheduler:leader:lock"
)

// LeaderElection Leader 选举
type LeaderElection struct {
	cfg        *config.SchedulerConfig
	repo       *repository.TaskRepository
	redisClient *redis.Client
	nodeID     string
	isLeader   bool
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewLeaderElection 创建 Leader 选举器
func NewLeaderElection(cfg *config.SchedulerConfig, repo *repository.TaskRepository, redisClient *redis.Client, nodeID string) *LeaderElection {
	ctx, cancel := context.WithCancel(context.Background())

	return &LeaderElection{
		cfg:        cfg,
		repo:       repo,
		redisClient: redisClient,
		nodeID:     nodeID,
		isLeader:   false,
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Start 启动 Leader 选举
func (l *LeaderElection) Start() {
	ticker := time.NewTicker(time.Duration(l.cfg.LeaderElectionInterval) * time.Second)
	defer ticker.Stop()

	// 立即尝试一次选举
	l.tryElectLeader()

	for {
		select {
		case <-ticker.C:
			l.tryElectLeader()
		case <-l.ctx.Done():
			fmt.Println("Leader election stopped")
			return
		}
	}
}

// tryElectLeader 尝试成为 Leader
func (l *LeaderElection) tryElectLeader() {
	ctx := context.Background()
	lockExpire := time.Duration(l.cfg.LockExpireTime) * time.Second

	// 尝试获取分布式锁
	success, err := l.redisClient.SetNX(ctx, leaderLockKey, l.nodeID, lockExpire).Result()
	if err != nil {
		fmt.Printf("Failed to acquire leader lock: %v\n", err)
		l.isLeader = false
		return
	}

	if success {
		// 成功获取锁，成为 Leader
		l.isLeader = true
		if err := l.repo.SetLeader(ctx, l.nodeID); err != nil {
			fmt.Printf("Failed to set leader in database: %v\n", err)
		}
		fmt.Printf("✓ Node %s is now the LEADER\n", l.nodeID)
	} else {
		// 检查当前 Leader 是否是自己
		currentLeader, err := l.redisClient.Get(ctx, leaderLockKey).Result()
		if err == nil && currentLeader == l.nodeID {
			l.isLeader = true
			// 续期
			l.redisClient.Expire(ctx, leaderLockKey, lockExpire)
			fmt.Printf("Leader lock renewed: %s\n", l.nodeID)
		} else {
			l.isLeader = false
			fmt.Printf("Node %s is a FOLLOWER (current leader: %s)\n", l.nodeID, currentLeader)
		}
	}
}

// IsLeader 是否是 Leader
func (l *LeaderElection) IsLeader() bool {
	return l.isLeader
}

// Stop 停止选举
func (l *LeaderElection) Stop() {
	l.cancel()

	// 如果是 Leader，释放锁
	if l.isLeader {
		ctx := context.Background()
		l.redisClient.Del(ctx, leaderLockKey)
		fmt.Printf("Leader lock released by %s\n", l.nodeID)
	}
}
