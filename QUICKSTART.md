# 快速启动指南

## 📋 前置要求

- Go 1.21+
- Docker & Docker Compose（可选，用于快速启动 MySQL 和 Redis）
- MySQL 8.0+（如果不使用 Docker）
- Redis 6.0+（如果不使用 Docker）

## 🚀 方式一：使用 Docker Compose（推荐）

### 1. 启动 MySQL 和 Redis

```bash
# 启动数据库服务
docker-compose up -d

# 查看服务状态
docker-compose ps
```

### 2. 下载依赖

```bash
go mod download
```

### 3. 运行项目

```bash
go run cmd/server/main.go
```

输出示例：
```
========================================
🚀 Starting Task Scheduler (Node: node-a1b2c3d4)
========================================
Worker Pool started with 100 workers
✓ Node node-a1b2c3d4 is now the LEADER
✓ Scheduler started successfully
🌐 HTTP Server listening on :8080
```

### 4. 测试 API

```bash
# 健康检查
curl http://localhost:8080/api/v1/health

# 创建任务
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试任务",
    "type": "immediate",
    "params": "{\"test\":\"data\"}"
  }'
```

### 5. 停止服务

```bash
# 停止项目（Ctrl+C）

# 停止 Docker 服务
docker-compose down
```

---

## 🛠️ 方式二：手动安装

### 1. 安装 MySQL

```bash
# macOS
brew install mysql
brew services start mysql

# Ubuntu/Debian
sudo apt-get install mysql-server
sudo systemctl start mysql

# Windows
# 下载安装包：https://dev.mysql.com/downloads/mysql/
```

### 2. 安装 Redis

```bash
# macOS
brew install redis
brew services start redis

# Ubuntu/Debian
sudo apt-get install redis-server
sudo systemctl start redis

# Windows
# 下载安装包：https://redis.io/download
```

### 3. 初始化数据库

```bash
# 连接 MySQL
mysql -u root -p

# 执行建表脚本
source scripts/schema.sql

# 或者直接执行
mysql -u root -p < scripts/schema.sql
```

### 4. 配置连接信息

编辑 `configs/config.yaml`：

```yaml
mysql:
  host: localhost
  port: 3306
  user: root
  password: your_password  # 修改为你的密码
  database: task_scheduler

redis:
  host: localhost
  port: 6379
  password: ""  # 如果有密码，填写密码
  db: 0
```

### 5. 运行项目

```bash
go mod download
go run cmd/server/main.go
```

---

## 🎯 功能演示

### 运行示例脚本

```bash
# 添加执行权限（Linux/macOS）
chmod +x scripts/*.sh

# 功能演示
./scripts/example_tasks.sh

# API 测试
./scripts/test_api.sh

# 性能测试
./scripts/benchmark.sh
```

### 手动测试

#### 1. 创建即时任务

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "数据同步任务",
    "type": "immediate",
    "params": "{\"source\":\"db1\",\"target\":\"db2\"}",
    "max_retry": 3,
    "priority": 10
  }'
```

响应：
```json
{
  "message": "Task created successfully",
  "task": {
    "task_id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "数据同步任务",
    "type": "immediate",
    "status": "pending",
    ...
  }
}
```

#### 2. 创建延时任务

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "订单超时取消",
    "type": "delay",
    "delay_seconds": 1800,
    "params": "{\"order_id\":\"12345\"}"
  }'
```

#### 3. 创建定时任务

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "每日报表",
    "type": "cron",
    "cron_expr": "0 0 2 * * *"
  }'
```

#### 4. 查询任务

```bash
curl http://localhost:8080/api/v1/tasks/{task_id}
```

#### 5. 查看任务日志

```bash
curl http://localhost:8080/api/v1/tasks/{task_id}/logs
```

#### 6. 暂停任务

```bash
curl -X POST http://localhost:8080/api/v1/tasks/{task_id}/pause
```

#### 7. 恢复任务

```bash
curl -X POST http://localhost:8080/api/v1/tasks/{task_id}/resume
```

#### 8. 删除任务

```bash
curl -X DELETE http://localhost:8080/api/v1/tasks/{task_id}
```

#### 9. 添加任务依赖（DAG）

```bash
# 先创建两个任务
TASK_A=$(curl -s -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"name":"任务A","type":"immediate"}' | jq -r '.task.task_id')

TASK_B=$(curl -s -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"name":"任务B","type":"immediate"}' | jq -r '.task.task_id')

# 添加依赖：B 依赖 A
curl -X POST http://localhost:8080/api/v1/dependencies \
  -H "Content-Type: application/json" \
  -d "{\"parent_task_id\":\"${TASK_A}\",\"child_task_id\":\"${TASK_B}\"}"
```

#### 10. 查看统计信息

```bash
curl http://localhost:8080/api/v1/statistics
```

响应：
```json
{
  "statistics": {
    "total_tasks": 1000,
    "success_tasks": 850,
    "failed_tasks": 100,
    "timeout_tasks": 50,
    "success_rate": "85.00%",
    "avg_duration_ms": 123.45
  },
  "time_range": {
    "start": "2024-01-01T00:00:00Z",
    "end": "2024-01-02T00:00:00Z"
  }
}
```

---

## 🔄 启动多节点（测试分布式功能）

### 终端 1 - 节点 1

```bash
go run cmd/server/main.go
```

### 终端 2 - 节点 2

```bash
# 修改端口避免冲突
# 编辑 configs/config.yaml，将 port 改为 8081
go run cmd/server/main.go
```

### 终端 3 - 节点 3

```bash
# 修改端口为 8082
go run cmd/server/main.go
```

观察输出，会看到：
- 只有一个节点显示 `✓ Node xxx is now the LEADER`
- 其他节点显示 `Node xxx is a FOLLOWER`

---

## 📊 监控与日志

### 查看日志

```bash
# 实时查看日志
tail -f logs/scheduler.log

# 查看 Docker 容器日志
docker-compose logs -f
```

### 查看数据库

```bash
# 连接 MySQL
mysql -u root -p task_scheduler

# 查看任务
SELECT * FROM tasks ORDER BY created_at DESC LIMIT 10;

# 查看执行日志
SELECT * FROM task_logs ORDER BY created_at DESC LIMIT 10;

# 查看节点心跳
SELECT * FROM node_heartbeat;

# 查看死信队列
SELECT * FROM dead_letter_queue;
```

### 查看 Redis

```bash
# 连接 Redis
redis-cli

# 查看所有 key
KEYS *

# 查看 Leader 锁
GET scheduler:leader:lock

# 查看任务锁
KEYS task:lock:*
```

---

## 🧪 测试

### 运行单元测试

```bash
go test -v ./...
```

### 运行性能测试

```bash
# 创建 1000 个测试任务
./scripts/benchmark.sh
```

---

## 🛑 常见问题

### Q1: 无法连接 MySQL

**解决**：
1. 检查 MySQL 是否启动：`docker-compose ps` 或 `mysql -u root -p`
2. 检查配置文件 `configs/config.yaml` 中的连接信息
3. 确保数据库已创建：`CREATE DATABASE task_scheduler;`

### Q2: 无法连接 Redis

**解决**：
1. 检查 Redis 是否启动：`docker-compose ps` 或 `redis-cli ping`
2. 检查配置文件中的 Redis 地址和端口

### Q3: 任务不执行

**解决**：
1. 检查任务状态：`curl http://localhost:8080/api/v1/tasks/{task_id}`
2. 查看日志：`tail -f logs/scheduler.log`
3. 确保至少有一个节点是 Leader

### Q4: 端口已被占用

**解决**：
1. 修改 `configs/config.yaml` 中的端口号
2. 或者关闭占用端口的程序：`lsof -ti:8080 | xargs kill`

---

## 📚 下一步

- 阅读 [架构设计文档](ARCHITECTURE.md) 了解系统设计
- 阅读 [面试准备指南](INTERVIEW.md) 准备面试
- 阅读 [简历模板](RESUME_TEMPLATE.md) 完善简历
- 查看 [API 文档](README.md#api-使用示例) 了解更多 API

---

## 🤝 反馈与贡献

如有问题或建议，欢迎提 Issue！
