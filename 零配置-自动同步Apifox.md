# 零配置自动同步到 Apifox

## 🎉 特性

✅ **无需写 Swagger 注释** - 只写代码就能生成文档
✅ **自动识别路由** - 从 Gin 路由自动提取接口信息
✅ **智能推断** - 自动推断接口描述、标签、参数
✅ **一键同步** - 运行一个命令就能上传到 Apifox
✅ **零学习成本** - 不需要学习 Swagger 注释规范

## 🚀 快速开始（2 步）

### 第 1 步：启动服务

```bash
cd task-scheduler
go run cmd/server/main.go
```

### 第 2 步：同步到 Apifox

```bash
# Windows
scripts\auto-export-apifox.bat

# Linux/Mac
./scripts/auto-export-apifox.sh

# 或使用 Make
make export-apifox
```

**首次运行会提示输入：**
- Apifox 项目 ID
- Apifox API Token

**之后每次运行都会自动同步！**

## 📝 工作原理

```
1. 启动服务
   ↓
2. 脚本从 http://localhost:8080/api/v1/docs/openapi 获取文档
   ↓
3. 系统自动分析所有路由：
   - GET /api/v1/tasks → "获取任务列表"
   - POST /api/v1/tasks → "创建任务"
   - GET /api/v1/tasks/:id → "获取单个任务"
   - DELETE /api/v1/tasks/:id → "删除任务"
   - POST /api/v1/tasks/:id/pause → "暂停任务"
   - ...（自动识别所有路由）
   ↓
4. 自动生成 OpenAPI 文档
   ↓
5. 上传到 Apifox
   ↓
6. 完成！
```

## 🎯 添加新接口

### 示例：添加更新任务接口

**只需写代码，无需任何注释！**

```go
// UpdateTask 更新任务
func (h *Handler) UpdateTask(c *gin.Context) {
    taskID := c.Param("id")
    var req UpdateTaskRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    // ... 更新逻辑
    c.JSON(200, gin.H{"message": "更新成功"})
}
```

**在 main.go 中注册路由：**

```go
v1.PUT("/tasks/:id", handler.UpdateTask)
```

**重启服务并同步：**

```bash
# 重启服务
go run cmd/server/main.go

# 同步到 Apifox
scripts\auto-export-apifox.bat
```

**完成！** Apifox 自动识别：
- 接口：`PUT /api/v1/tasks/:id`
- 描述：`更新任务`
- 标签：`任务管理`
- 参数：`id`（路径参数）
- 请求体：JSON

## 📊 自动识别规则

### 1. 接口描述

| 路由 | 自动识别为 |
|------|-----------|
| `GET /tasks` | 获取任务列表 |
| `GET /tasks/:id` | 获取单个任务 |
| `POST /tasks` | 创建任务 |
| `PUT /tasks/:id` | 更新任务 |
| `DELETE /tasks/:id` | 删除任务 |
| `POST /tasks/:id/pause` | 暂停任务 |
| `POST /tasks/:id/resume` | 恢复任务 |
| `GET /tasks/:id/logs` | 获取任务日志 |

### 2. 标签分组

| 路径包含 | 自动分配标签 |
|---------|-------------|
| `/tasks` | 任务管理 |
| `/dependencies` | 任务依赖 |
| `/statistics` | 统计分析 |
| `/health` | 系统 |

### 3. 参数识别

- **路径参数**：自动识别 `:id`、`:name` 等
- **请求体**：POST/PUT/PATCH 自动添加 JSON 请求体
- **响应**：所有接口默认 200 成功响应

## 🔧 常用命令

```bash
# 启动服务
go run cmd/server/main.go

# 同步到 Apifox
make export-apifox

# 或直接运行脚本
scripts\auto-export-apifox.bat  # Windows
./scripts/auto-export-apifox.sh # Linux/Mac
```

## 📂 文件说明

```
task-scheduler/
├── internal/api/
│   └── auto_export.go          # ⭐ 自动导出核心代码
├── scripts/
│   ├── auto-export-apifox.bat  # ⭐ Windows 同步脚本
│   └── auto-export-apifox.sh   # ⭐ Linux/Mac 同步脚本
├── .apifox.config              # Apifox 配置（自动生成）
└── api-export.json             # 导出的文档（临时文件）
```

## 🎓 对比传统方式

### ❌ 传统 Swagger 方式

```go
// CreateTask 创建任务
// @Summary 创建任务
// @Description 创建新的任务（即时/延时/定时）
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param task body CreateTaskRequest true "任务信息"
// @Success 201 {object} TaskResponse "任务创建成功"
// @Failure 400 {object} ErrorResponse "请求参数错误"
// @Router /tasks [post]
func CreateTask(c *gin.Context) {
    // 代码...
}
```

需要：
- ❌ 学习 Swagger 注释语法
- ❌ 为每个接口写 10+ 行注释
- ❌ 手动维护注释和代码同步
- ❌ 安装 swag 工具
- ❌ 运行 swag init 生成文档

### ✅ 零配置方式（本方案）

```go
// CreateTask 创建任务
func CreateTask(c *gin.Context) {
    // 代码...
}
```

只需：
- ✅ 写一行简单注释（或不写）
- ✅ 运行脚本同步
- ✅ 完成！

## 💡 优势

1. **学习成本低** - 不需要学习 Swagger 注释规范
2. **维护成本低** - 不需要维护大量注释
3. **不易出错** - 自动从路由提取，不会手写错误
4. **更新及时** - 添加路由即可，不会忘记更新文档

## ⚙️ 配置说明

### Apifox 配置

首次运行会生成 `.apifox.config` 文件：

```
PROJECT_ID=your_project_id
API_TOKEN=your_api_token
```

**获取方法：**

1. 登录 Apifox: https://app.apifox.com
2. 打开项目 → 【项目设置】→ 【项目概览】→ 复制项目 ID
3. 【自动化】→ 【API Token】→ 创建 Token

### 重新配置

删除 `.apifox.config` 文件，重新运行脚本即可。

## 🔄 日常工作流程

```bash
# 1. 写代码（无需注释）
vim internal/api/handler.go

# 2. 注册路由
vim cmd/server/main.go

# 3. 重启服务
go run cmd/server/main.go

# 4. 同步到 Apifox
make export-apifox

# 完成！
```

## ❓ 常见问题

### Q: 可以自定义接口描述吗？

可以！修改 `internal/api/auto_export.go` 中的 `inferSummary` 函数，添加你的规则。

### Q: 不启动服务可以导出吗？

不行，必须启动服务。因为文档是从运行中的服务动态提取的。

### Q: 支持请求/响应示例吗？

当前版本自动生成基本结构。如需详细示例，可在 Apifox 中手动补充。

### Q: 旧的 Swagger 文件还在吗？

已全部删除：
- ✅ 删除了所有 Swagger 注释
- ✅ 删除了 docs/ 目录
- ✅ 删除了 swag 相关代码
- ✅ 保留了基础框架

## 📚 相关文档

- **本文档**: 零配置自动同步
- `README.md`: 项目主文档
- `ARCHITECTURE.md`: 架构说明

## 🎊 总结

**传统方式：** 写代码 → 写注释 → 生成文档 → 上传
**零配置方式：** 写代码 → 上传 ✅

更简单、更快速、更不容易出错！

---

**Happy Coding! 🚀**
