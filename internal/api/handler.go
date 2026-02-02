package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"task-scheduler/internal/dag"
	"task-scheduler/internal/model"
	"task-scheduler/internal/repository"
)

// Handler API 处理器
type Handler struct {
	repo *repository.TaskRepository
	dag  *dag.DAG
}

// NewHandler 创建处理器
func NewHandler(repo *repository.TaskRepository, dag *dag.DAG) *Handler {
	return &Handler{
		repo: repo,
		dag:  dag,
	}
}

// CreateTaskRequest 创建任务请求
type CreateTaskRequest struct {
	Name         string `json:"name" binding:"required"`
	Type         string `json:"type" binding:"required,oneof=cron delay immediate"`
	CronExpr     string `json:"cron_expr,omitempty"`
	DelaySeconds int    `json:"delay_seconds,omitempty"`
	Params       string `json:"params,omitempty"`
	MaxRetry     int    `json:"max_retry,omitempty"`
	Priority     int    `json:"priority,omitempty"`
	Timeout      int    `json:"timeout,omitempty"`
}

// CreateTask 创建任务
func (h *Handler) CreateTask(c *gin.Context) {
	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task := &model.Task{
		TaskID:       uuid.New().String(),
		Name:         req.Name,
		Type:         req.Type,
		CronExpr:     req.CronExpr,
		DelaySeconds: req.DelaySeconds,
		Params:       req.Params,
		Status:       model.TaskStatusPending,
		MaxRetry:     3,
		Priority:     req.Priority,
		Timeout:      300,
	}

	if req.MaxRetry > 0 {
		task.MaxRetry = req.MaxRetry
	}
	if req.Timeout > 0 {
		task.Timeout = req.Timeout
	}

	// 处理延时任务
	if task.Type == model.TaskTypeDelay && task.DelaySeconds > 0 {
		nextRun := time.Now().Add(time.Duration(task.DelaySeconds) * time.Second)
		task.NextRunTime = &nextRun
	}

	if err := h.repo.CreateTask(c.Request.Context(), task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Task created successfully",
		"task":    task,
	})
}

// GetTask 获取任务
func (h *Handler) GetTask(c *gin.Context) {
	taskID := c.Param("id")

	task, err := h.repo.GetTask(c.Request.Context(), taskID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"task": task})
}

// ListTasks 获取任务列表
func (h *Handler) ListTasks(c *gin.Context) {
	// 获取查询参数
	status := c.Query("status")
	page := 1
	pageSize := 20

	if p := c.Query("page"); p != "" {
		if val, err := strconv.Atoi(p); err == nil && val > 0 {
			page = val
		}
	}

	if ps := c.Query("page_size"); ps != "" {
		if val, err := strconv.Atoi(ps); err == nil && val > 0 && val <= 100 {
			pageSize = val
		}
	}

	tasks, total, err := h.repo.ListTasks(c.Request.Context(), status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tasks": tasks,
		"pagination": gin.H{
			"page":       page,
			"page_size":  pageSize,
			"total":      total,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

// DeleteTask 删除任务
func (h *Handler) DeleteTask(c *gin.Context) {
	taskID := c.Param("id")

	if err := h.repo.DeleteTask(c.Request.Context(), taskID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}

// PauseTask 暂停任务
func (h *Handler) PauseTask(c *gin.Context) {
	taskID := c.Param("id")

	if err := h.repo.UpdateTaskStatus(c.Request.Context(), taskID, model.TaskStatusPaused); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task paused successfully"})
}

// ResumeTask 恢复任务
func (h *Handler) ResumeTask(c *gin.Context) {
	taskID := c.Param("id")

	if err := h.repo.UpdateTaskStatus(c.Request.Context(), taskID, model.TaskStatusPending); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task resumed successfully"})
}

// GetTaskLogs 获取任务日志
func (h *Handler) GetTaskLogs(c *gin.Context) {
	taskID := c.Param("id")

	logs, err := h.repo.GetTaskLogs(c.Request.Context(), taskID, 50)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

// AddDependencyRequest 添加依赖请求
type AddDependencyRequest struct {
	ParentTaskID string `json:"parent_task_id" binding:"required"`
	ChildTaskID  string `json:"child_task_id" binding:"required"`
}

// AddDependency 添加任务依赖
func (h *Handler) AddDependency(c *gin.Context) {
	var req AddDependencyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.dag.AddDependency(c.Request.Context(), req.ParentTaskID, req.ChildTaskID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Dependency added successfully"})
}

// GetStatistics 获取任务统计信息
func (h *Handler) GetStatistics(c *gin.Context) {
	// 默认查询最近24小时的统计
	endTime := time.Now()
	startTime := endTime.Add(-24 * time.Hour)

	stats, err := h.repo.GetTaskStatistics(c.Request.Context(), startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"statistics": stats,
		"time_range": gin.H{
			"start": startTime,
			"end":   endTime,
		},
	})
}

// HealthCheck 健康检查
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"time":   time.Now(),
	})
}
