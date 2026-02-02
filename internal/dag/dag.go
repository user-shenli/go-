package dag

import (
	"context"
	"fmt"
	"sync"

	"task-scheduler/internal/model"
	"task-scheduler/internal/repository"
)

// DAG 有向无环图任务编排
type DAG struct {
	repo *repository.TaskRepository
	mu   sync.RWMutex
}

// NewDAG 创建 DAG
func NewDAG(repo *repository.TaskRepository) *DAG {
	return &DAG{
		repo: repo,
	}
}

// AddDependency 添加任务依赖关系
func (d *DAG) AddDependency(ctx context.Context, parentTaskID, childTaskID string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// 检查是否会形成环
	if err := d.checkCycle(ctx, parentTaskID, childTaskID); err != nil {
		return err
	}

	// 创建依赖关系
	dep := &model.TaskDependency{
		ParentTaskID: parentTaskID,
		ChildTaskID:  childTaskID,
	}

	return d.repo.CreateDependency(ctx, dep)
}

// checkCycle 检查是否会形成环（DFS）
func (d *DAG) checkCycle(ctx context.Context, parentTaskID, childTaskID string) error {
	visited := make(map[string]bool)
	return d.dfs(ctx, childTaskID, parentTaskID, visited)
}

// dfs 深度优先搜索
func (d *DAG) dfs(ctx context.Context, current, target string, visited map[string]bool) error {
	if current == target {
		return fmt.Errorf("cycle detected: adding dependency would create a cycle")
	}

	if visited[current] {
		return nil
	}

	visited[current] = true

	// 获取当前节点的所有子节点
	children, err := d.repo.GetChildTasks(ctx, current)
	if err != nil {
		return err
	}

	for _, child := range children {
		if err := d.dfs(ctx, child.TaskID, target, visited); err != nil {
			return err
		}
	}

	return nil
}

// CanExecute 检查任务是否可以执行（所有父任务都已完成）
func (d *DAG) CanExecute(ctx context.Context, taskID string) (bool, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	parents, err := d.repo.GetParentTasks(ctx, taskID)
	if err != nil {
		return false, err
	}

	// 没有父任务，可以执行
	if len(parents) == 0 {
		return true, nil
	}

	// 检查所有父任务是否都已完成
	for _, parent := range parents {
		if parent.Status != model.TaskStatusCompleted {
			return false, nil
		}
	}

	return true, nil
}

// TriggerChildTasks 触发子任务
func (d *DAG) TriggerChildTasks(ctx context.Context, parentTaskID string) ([]*model.Task, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	children, err := d.repo.GetChildTasks(ctx, parentTaskID)
	if err != nil {
		return nil, err
	}

	var readyTasks []*model.Task
	for _, child := range children {
		// 检查子任务是否可以执行
		canExec, err := d.CanExecute(ctx, child.TaskID)
		if err != nil {
			return nil, err
		}

		if canExec && child.Status == model.TaskStatusPending {
			readyTasks = append(readyTasks, child)
		}
	}

	return readyTasks, nil
}

// GetExecutionOrder 获取任务执行顺序（拓扑排序）
func (d *DAG) GetExecutionOrder(ctx context.Context, taskIDs []string) ([]string, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	// 入度表
	inDegree := make(map[string]int)
	// 邻接表
	adjList := make(map[string][]string)

	// 初始化
	for _, taskID := range taskIDs {
		inDegree[taskID] = 0
		adjList[taskID] = []string{}
	}

	// 构建图
	for _, taskID := range taskIDs {
		children, err := d.repo.GetChildTasks(ctx, taskID)
		if err != nil {
			return nil, err
		}

		for _, child := range children {
			// 只考虑在给定任务列表中的依赖
			if _, exists := inDegree[child.TaskID]; exists {
				adjList[taskID] = append(adjList[taskID], child.TaskID)
				inDegree[child.TaskID]++
			}
		}
	}

	// 拓扑排序 (Kahn's Algorithm)
	var queue []string
	for taskID, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, taskID)
		}
	}

	var result []string
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		for _, neighbor := range adjList[current] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	// 检查是否存在环
	if len(result) != len(taskIDs) {
		return nil, fmt.Errorf("cycle detected in task dependencies")
	}

	return result, nil
}
