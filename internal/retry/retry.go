package retry

import (
	"context"
	"fmt"
	"math"
	"time"

	"task-scheduler/internal/config"
)

// RetryStrategy 重试策略
type RetryStrategy struct {
	cfg *config.RetryConfig
}

// NewRetryStrategy 创建重试策略
func NewRetryStrategy(cfg *config.RetryConfig) *RetryStrategy {
	return &RetryStrategy{cfg: cfg}
}

// CalculateBackoff 计算指数退避时间
func (r *RetryStrategy) CalculateBackoff(retryCount int) time.Duration {
	// 指数退避公式: initialInterval * (multiplier ^ retryCount)
	backoff := float64(r.cfg.InitialInterval) * math.Pow(r.cfg.Multiplier, float64(retryCount))

	// 不超过最大间隔
	if backoff > float64(r.cfg.MaxInterval) {
		backoff = float64(r.cfg.MaxInterval)
	}

	return time.Duration(backoff) * time.Second
}

// ShouldRetry 判断是否应该重试
func (r *RetryStrategy) ShouldRetry(retryCount, maxRetry int) bool {
	return retryCount < maxRetry
}

// ExecuteWithRetry 带重试的执行
func (r *RetryStrategy) ExecuteWithRetry(ctx context.Context, maxRetry int, fn func() error) error {
	var lastErr error

	for attempt := 0; attempt <= maxRetry; attempt++ {
		// 第一次执行不需要等待
		if attempt > 0 {
			backoff := r.CalculateBackoff(attempt - 1)
			fmt.Printf("Retry attempt %d after %v\n", attempt, backoff)

			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return fmt.Errorf("retry cancelled: %w", ctx.Err())
			}
		}

		// 执行函数
		err := fn()
		if err == nil {
			return nil // 执行成功
		}

		lastErr = err
		fmt.Printf("Attempt %d failed: %v\n", attempt+1, err)
	}

	return fmt.Errorf("all retry attempts failed, last error: %w", lastErr)
}

// BackoffConfig 退避配置
type BackoffConfig struct {
	InitialInterval time.Duration
	MaxInterval     time.Duration
	Multiplier      float64
}

// ExponentialBackoff 指数退避实现
type ExponentialBackoff struct {
	config BackoffConfig
}

// NewExponentialBackoff 创建指数退避
func NewExponentialBackoff(cfg BackoffConfig) *ExponentialBackoff {
	return &ExponentialBackoff{config: cfg}
}

// Next 获取下一个退避时间
func (e *ExponentialBackoff) Next(attempt int) time.Duration {
	backoff := float64(e.config.InitialInterval) * math.Pow(e.config.Multiplier, float64(attempt))
	if backoff > float64(e.config.MaxInterval) {
		backoff = float64(e.config.MaxInterval)
	}
	return time.Duration(backoff)
}
