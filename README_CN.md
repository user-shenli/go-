# 快速启动指南（Windows）

## 🚀 最简单的启动方式

### 步骤 1: 启动 Docker Desktop

1. 打开 Docker Desktop 应用程序
2. 等待 Docker 引擎启动完成（右下角图标变绿）

### 步骤 2: 运行启动脚本

双击运行 `start.bat` 文件，或在命令行中执行：

```bash
start.bat
```

脚本会自动：
- ✅ 检查 Docker 状态
- ✅ 启动 MySQL 和 Redis 容器
- ✅ 等待数据库初始化
- ✅ 下载 Go 依赖
- ✅ 启动任务调度器

---

## 🛠️ 如果 Docker Desktop 未安装

### 方案一：安装 Docker Desktop（推荐）

1. 下载：https://www.docker.com/products/docker-desktop/
2. 安装并启动
3. 运行 `start.bat`

### 方案二：手动安装 MySQL 和 Redis

#### 1. 安装 MySQL

**选项 A：使用 Chocolatey**
```bash
choco install mysql
```

**选项 B：手动安装**
1. 下载：https://dev.mysql.com/downloads/mysql/
2. 安装并启动 MySQL 服务

#### 2. 安装 Redis

**选项 A：使用 Chocolatey**
```bash
choco install redis-64
```

**选项 B：手动安装**
1. 下载：https://github.com/microsoftarchive/redis/releases
2. 解压并运行 `redis-server.exe`

#### 3. 初始化数据库

```bash
# 连接 MySQL
mysql -u root -p

# 执行建表脚本
source scripts/schema.sql
```

或者直接执行：
```bash
mysql -u root -p < scripts\schema.sql
```

#### 4. 配置连接信息

编辑 `configs/config.yaml`，修改 MySQL 密码：

```yaml
mysql:
  password: your_password  # 改为你的密码
```

#### 5. 运行项目

```bash
go run cmd\server\main.go
```

---

## 📝 测试 API

项目启动后，在新的命令行窗口测试：

### 健康检查

```bash
curl http://localhost:8080/api/v1/health
```

### 创建任务

```bash
curl -X POST http://localhost:8080/api/v1/tasks -H "Content-Type: application/json" -d "{\"name\":\"测试任务\",\"type\":\"immediate\"}"
```

### 查看统计

```bash
curl http://localhost:8080/api/v1/statistics
```

---

## ❌ 常见问题

### Q1: Docker 未运行

**错误信息**：
```
unable to get image 'redis:7-alpine': error during connect
```

**解决方法**：
1. 启动 Docker Desktop
2. 等待 Docker 引擎完全启动（右下角图标变绿）
3. 重新运行 `start.bat`

### Q2: 端口被占用

**错误信息**：
```
bind: address already in use
```

**解决方法**：

**方案 A：关闭占用端口的程序**
```bash
# 查找占用 8080 端口的进程
netstat -ano | findstr :8080

# 结束进程（替换 PID 为实际进程 ID）
taskkill /PID <PID> /F
```

**方案 B：修改配置文件端口**

编辑 `configs/config.yaml`：
```yaml
server:
  port: 8081  # 改为其他端口
```

### Q3: 无法连接数据库

**错误信息**：
```
Failed to connect to MySQL
```

**解决方法**：
1. 检查 Docker 容器状态：`docker-compose ps`
2. 查看容器日志：`docker-compose logs mysql`
3. 重启容器：`docker-compose restart mysql`

### Q4: Go 依赖下载失败

**解决方法**：

**方案 A：配置 Go 代理（中国大陆用户）**
```bash
go env -w GOPROXY=https://goproxy.cn,direct
```

**方案 B：重新下载**
```bash
go clean -modcache
go mod download
```

---

## 🎯 下一步

- 查看完整文档：[README.md](README.md)
- 快速开始：[QUICKSTART.md](QUICKSTART.md)
- 架构设计：[ARCHITECTURE.md](ARCHITECTURE.md)
- 面试准备：[INTERVIEW.md](INTERVIEW.md)
- 简历模板：[RESUME_TEMPLATE.md](RESUME_TEMPLATE.md)

---

## 🆘 需要帮助？

如果遇到其他问题，请检查：

1. **系统要求**
   - Go 1.21+
   - Docker Desktop（或 MySQL 8.0+ 和 Redis 6.0+）
   - 8GB+ 内存

2. **日志文件**
   - 查看 `logs/scheduler.log`
   - 查看容器日志：`docker-compose logs`

3. **重启服务**
   ```bash
   # 停止容器
   docker-compose down

   # 清理并重新启动
   docker-compose up -d --force-recreate
   ```
