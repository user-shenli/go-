package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"task-scheduler/internal/api"
	"task-scheduler/internal/config"
	"task-scheduler/internal/dag"
	"task-scheduler/internal/repository"
	"task-scheduler/internal/scheduler"
	"task-scheduler/internal/worker"
	mysqlPkg "task-scheduler/pkg/mysql"
	redisPkg "task-scheduler/pkg/redis"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 连接 MySQL
	db, err := mysqlPkg.NewClient(&cfg.MySQL)
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}

	// 连接 Redis
	redisClient, err := redisPkg.NewClient(&cfg.Redis)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	// 创建仓库
	repo := repository.NewRepository(db)

	// 创建 DAG 管理器
	dagManager := dag.NewDAG(repo.TaskRepository)

	// 创建 Worker 池
	workerPool := worker.NewWorkerPool(cfg.Worker.PoolSize, cfg.Worker.QueueSize)

	// 生成节点 ID
	nodeID := fmt.Sprintf("node-%s", uuid.New().String()[:8])

	// 创建调度器
	sched := scheduler.NewScheduler(cfg, repo.TaskRepository, redisClient, workerPool, nodeID)

	// 启动调度器
	if err := sched.Start(); err != nil {
		log.Fatalf("Failed to start scheduler: %v", err)
	}

	// 创建 API 服务
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// 创建 API 处理器
	handler := api.NewHandler(repo.TaskRepository, dagManager)

	// 保存 router 到 context，用于自动导出
	router.Use(func(c *gin.Context) {
		c.Set("router", router)
		c.Next()
	})

	// 首页欢迎页面
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"project":  "分布式任务调度与执行平台",
			"version":  "1.0.0",
			"status":   "running",
			"node_id":  nodeID,
			"api_docs": "请访问 /api/v1/ 路径下的接口",
			"endpoints": gin.H{
				"health":      "GET /api/v1/health",
				"api_docs":    "GET /api/v1/docs/openapi (OpenAPI 规范文档)",
				"create_task": "POST /api/v1/tasks",
				"list_tasks":  "GET /api/v1/tasks",
				"get_task":    "GET /api/v1/tasks/:id",
				"statistics":  "GET /api/v1/statistics",
			},
		})
	})

	// 注册路由
	v1 := router.Group("/api/v1")
	{
		// 健康检查
		v1.GET("/health", handler.HealthCheck)

		// API 文档（自动生成，无需注释）
		v1.GET("/docs/openapi", handler.ExportAPIDocs)

		// 任务管理
		v1.POST("/tasks", handler.CreateTask)
		v1.GET("/tasks", handler.ListTasks)
		v1.GET("/tasks/:id", handler.GetTask)
		v1.DELETE("/tasks/:id", handler.DeleteTask)
		v1.POST("/tasks/:id/pause", handler.PauseTask)
		v1.POST("/tasks/:id/resume", handler.ResumeTask)

		// 任务日志
		v1.GET("/tasks/:id/logs", handler.GetTaskLogs)

		// 任务依赖
		v1.POST("/dependencies", handler.AddDependency)

		// 统计信息
		v1.GET("/statistics", handler.GetStatistics)
	}

	// 启动 HTTP 服务
	go func() {
		addr := fmt.Sprintf(":%d", cfg.Server.Port)
		fmt.Printf("🌐 HTTP Server listening on %s\n", addr)
		if err := router.Run(addr); err != nil {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	// 等待退出信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\n========================================")
	fmt.Println("🛑 Shutting down gracefully...")
	fmt.Println("========================================")

	// 停止调度器
	sched.Stop()

	fmt.Println("✓ Shutdown completed")
}
