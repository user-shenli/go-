package worker

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Job 任务接口
type Job interface {
	Execute(ctx context.Context) error
}

// WorkerPool Goroutine 池
type WorkerPool struct {
	workers   int
	jobQueue  chan Job
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
	closeChan chan struct{}
	closed    bool
	mu        sync.Mutex
}

// NewWorkerPool 创建 Worker 池
func NewWorkerPool(workers, queueSize int) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())
	return &WorkerPool{
		workers:   workers,
		jobQueue:  make(chan Job, queueSize),
		ctx:       ctx,
		cancel:    cancel,
		closeChan: make(chan struct{}),
		closed:    false,
	}
}

// Start 启动 Worker 池
func (p *WorkerPool) Start() {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	fmt.Printf("Worker Pool started with %d workers\n", p.workers)
}

// worker 工作协程
func (p *WorkerPool) worker(id int) {
	defer p.wg.Done()
	fmt.Printf("Worker %d started\n", id)

	for {
		select {
		case job, ok := <-p.jobQueue:
			if !ok {
				fmt.Printf("Worker %d stopped (channel closed)\n", id)
				return
			}

			// 执行任务
			p.executeJob(id, job)

		case <-p.ctx.Done():
			fmt.Printf("Worker %d stopped (context cancelled)\n", id)
			return
		}
	}
}

// executeJob 执行任务，带超时和panic恢复
func (p *WorkerPool) executeJob(workerID int, job Job) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Worker %d: panic recovered: %v\n", workerID, r)
		}
	}()

	// 设置任务执行超时
	ctx, cancel := context.WithTimeout(p.ctx, 5*time.Minute)
	defer cancel()

	if err := job.Execute(ctx); err != nil {
		fmt.Printf("Worker %d: job execution failed: %v\n", workerID, err)
	}
}

// Submit 提交任务
func (p *WorkerPool) Submit(job Job) error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return fmt.Errorf("worker pool is closed")
	}
	p.mu.Unlock()

	select {
	case p.jobQueue <- job:
		return nil
	case <-p.ctx.Done():
		return fmt.Errorf("worker pool is shutting down")
	default:
		return fmt.Errorf("job queue is full")
	}
}

// Stop 停止 Worker 池
func (p *WorkerPool) Stop() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	p.mu.Unlock()

	fmt.Println("Stopping Worker Pool...")

	// 关闭任务队列
	close(p.jobQueue)

	// 取消上下文
	p.cancel()

	// 等待所有 worker 完成
	p.wg.Wait()

	close(p.closeChan)
	fmt.Println("Worker Pool stopped")
}

// WaitForShutdown 等待关闭完成
func (p *WorkerPool) WaitForShutdown() {
	<-p.closeChan
}

// GetQueueSize 获取队列当前大小
func (p *WorkerPool) GetQueueSize() int {
	return len(p.jobQueue)
}

// GetQueueCapacity 获取队列容量
func (p *WorkerPool) GetQueueCapacity() int {
	return cap(p.jobQueue)
}
