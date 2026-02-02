# 🦊 使用 Apifox 测试任务调度平台

## 为什么推荐 Apifox？

Apifox = Postman + Swagger + Mock，功能更强大：
- ✅ API 设计
- ✅ API 调试
- ✅ API 文档
- ✅ API Mock
- ✅ API 自动化测试

## 🚀 快速开始

### 方法一：导入 Postman Collection（推荐）

1. **打开 Apifox**
   - 官网下载：https://apifox.com/
   - 或在线使用：https://app.apifox.com/

2. **创建项目**
   - 点击 "新建项目"
   - 项目名称：`任务调度平台`

3. **导入 API**
   - 点击 "导入"
   - 选择 "Postman"
   - 导入文件：`postman_collection.json`
   - 点击 "确认导入"

4. **设置环境变量**
   - 点击 "环境管理"
   - 新建环境：`本地开发`
   - 添加变量：
     - `base_url`: `http://localhost:8080`
     - `task_id`: `空`（后续测试时会自动填充）

5. **开始测试**
   - 左侧选择任意接口
   - 点击 "发送"
   - 查看响应结果

### 方法二：手动添加 API（学习推荐）

#### 1. 健康检查接口

```
方法：GET
URL：{{base_url}}/api/v1/health
```

**响应示例：**
```json
{
  "status": "healthy",
  "time": "2026-02-02T15:10:00Z"
}
```

#### 2. 创建即时任务

```
方法：POST
URL：{{base_url}}/api/v1/tasks
Headers：Content-Type: application/json
```

**请求体：**
```json
{
  "name": "测试任务",
  "type": "immediate",
  "params": "{\"test\":\"data\"}",
  "max_retry": 3,
  "priority": 10
}
```

**响应示例：**
```json
{
  "message": "Task created successfully",
  "task": {
    "task_id": "558ba7a5-7b75-4564-bc9b-a11926ee95ab",
    "name": "测试任务",
    "type": "immediate",
    "status": "pending"
  }
}
```

**后置操作（Apifox 特色功能）：**
```javascript
// 自动提取 task_id 并保存到环境变量
pm.environment.set("task_id", pm.response.json().task.task_id);
```

#### 3. 查询任务

```
方法：GET
URL：{{base_url}}/api/v1/tasks/{{task_id}}
```

使用上一步自动保存的 `task_id`。

## 📚 完整 API 列表（供 Apifox 导入）

### 接口分组

#### 📁 任务管理
- POST `/api/v1/tasks` - 创建任务
- GET `/api/v1/tasks/:id` - 查询任务
- DELETE `/api/v1/tasks/:id` - 删除任务
- POST `/api/v1/tasks/:id/pause` - 暂停任务
- POST `/api/v1/tasks/:id/resume` - 恢复任务

#### 📁 日志与监控
- GET `/api/v1/tasks/:id/logs` - 查看任务日志
- GET `/api/v1/statistics` - 系统统计
- GET `/api/v1/health` - 健康检查

#### 📁 DAG 编排
- POST `/api/v1/dependencies` - 添加任务依赖

## 🎯 Apifox 高级功能

### 1. 环境变量

```
base_url = http://localhost:8080
task_id = （动态获取）
parent_task_id = （动态获取）
child_task_id = （动态获取）
```

### 2. 前置脚本

在 "创建任务" 接口的前置脚本中：
```javascript
// 生成随机任务名称
pm.environment.set("task_name", "测试任务-" + Date.now());
```

### 3. 后置脚本

在 "创建任务" 接口的后置脚本中：
```javascript
// 提取 task_id
const response = pm.response.json();
if (response.task && response.task.task_id) {
    pm.environment.set("task_id", response.task.task_id);
    console.log("Task ID saved:", response.task.task_id);
}

// 断言测试
pm.test("任务创建成功", function() {
    pm.expect(response.message).to.equal("Task created successfully");
});

pm.test("任务状态为 pending", function() {
    pm.expect(response.task.status).to.equal("pending");
});
```

### 4. 自动化测试流程

**测试用例：创建任务 → 查询任务 → 删除任务**

1. **接口1：创建任务**
   - 后置脚本：保存 `task_id`

2. **接口2：查询任务**
   - URL：`/api/v1/tasks/{{task_id}}`
   - 断言：状态为 `completed` 或 `pending`

3. **接口3：删除任务**
   - URL：`/api/v1/tasks/{{task_id}}`
   - 断言：删除成功

**运行方式：**
- 点击 "自动化测试"
- 选择这3个接口
- 点击 "运行"
- 查看测试报告

## 🎬 测试场景示例

### 场景1：基础功能测试

```
1. 健康检查 → 确认服务运行
2. 创建即时任务 → 获取 task_id
3. 查询任务 → 验证状态为 completed
4. 查看日志 → 验证执行记录
5. 删除任务 → 清理数据
```

### 场景2：延时任务测试

```
1. 创建延时任务（10秒）→ 获取 task_id
2. 立即查询任务 → 状态应为 pending
3. 等待 12 秒
4. 再次查询任务 → 状态应为 completed
```

### 场景3：DAG 任务测试

```
1. 创建任务 A → 获取 task_A_id
2. 创建任务 B → 获取 task_B_id
3. 添加依赖 A→B
4. 查询任务 B → 应等待任务 A 完成
```

### 场景4：重试机制测试

```
1. 创建会失败的任务（max_retry=3）
2. 查询任务日志
3. 验证重试次数
4. 查看死信队列
```

## 📊 Apifox 特有优势

### 1. API 文档自动生成

Apifox 会自动生成漂亮的 API 文档，可以：
- 分享给团队成员
- 导出为 Markdown/HTML
- 在线查看

### 2. Mock 数据

可以在后端还未开发时，先用 Mock 数据测试前端：
```json
{
  "task_id": "@uuid",
  "name": "@ctitle",
  "status": "pending",
  "created_at": "@datetime"
}
```

### 3. 数据模型管理

定义数据结构，自动校验响应：
```typescript
interface Task {
  task_id: string;
  name: string;
  type: "immediate" | "delay" | "cron";
  status: "pending" | "running" | "completed" | "failed";
  created_at: string;
}
```

### 4. 团队协作

- 云端同步
- 权限管理
- 变更历史
- 评论讨论

## 🎓 面试演示技巧

**使用 Apifox 演示项目时：**

1. **打开 Apifox**，展示 API 列表
   - "你看，这是我设计的 9 个 RESTful API"

2. **点击 "创建任务"**，发送请求
   - "这里演示创建一个即时任务"

3. **查看响应**，指出关键字段
   - "返回的 task_id 是任务的唯一标识"

4. **点击 "查询任务"**，展示任务状态
   - "任务已经执行完成，状态是 completed"

5. **展示统计信息**
   - "系统已经执行了 100 个任务，成功率 85%"

6. **演示 DAG 功能**
   - "支持复杂的任务依赖关系"

**加分项：**
- ✅ 使用环境变量管理配置
- ✅ 编写自动化测试脚本
- ✅ 展示后置脚本提取数据
- ✅ 演示批量测试功能

## 💡 常见问题

### Q: Apifox 和 Postman 哪个更好？

**A:**
- **Postman**：国际知名，生态丰富
- **Apifox**：国产软件，中文友好，功能更全面

**建议**：
- 简历上写 "熟练使用 Postman/Apifox 进行 API 测试"
- 两个都会用最好

### Q: 如何导出 Apifox 文档给面试官看？

**A:**
1. 点击 "文档" 标签
2. 点击 "导出"
3. 选择 "Markdown" 或 "HTML"
4. 发送给面试官

### Q: 可以把 Apifox 项目分享给别人吗？

**A:** 可以！
1. 点击 "分享"
2. 生成分享链接
3. 别人打开链接即可查看

## 📝 总结

使用 Apifox 测试任务调度平台的优势：

| 功能 | Apifox | Postman | curl |
|------|--------|---------|------|
| 图形界面 | ✅ | ✅ | ❌ |
| 中文支持 | ✅ | ⚠️ | ❌ |
| API 文档 | ✅ | ⚠️ | ❌ |
| Mock 数据 | ✅ | ⚠️ | ❌ |
| 自动化测试 | ✅ | ✅ | ⚠️ |
| 团队协作 | ✅ | ✅💰 | ❌ |
| 学习成本 | 低 | 低 | 中 |

**推荐指数**：⭐⭐⭐⭐⭐

---

**立即开始**：
1. 下载 Apifox：https://apifox.com/
2. 导入 `postman_collection.json`
3. 开始测试！
