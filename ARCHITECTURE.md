# 系统架构设计文档

## 1. 系统概述

这是一个基于 Go 语言开发的分布式任务调度与执行平台，支持定时任务、延时任务、即时任务的调度与执行，具备完善的容错机制和监控能力。

## 2. 核心组件

### 2.1 调度器（Scheduler）

**职责**：
- 扫描待执行的任务
- 分发任务到 Worker Pool
- 管理任务生命周期

**核心机制**：
1. **Leader 选举**：只有 Leader 节点负责任务扫描和分发
2. **分布式锁**：确保同一任务不被多个节点重复执行
3. **心跳机制**：监控节点健康状态

**工作流程**：
```
1. 启动时参与 Leader 选举
2. Leader 节点定时扫描待执行任务
3. 对每个任务获取分布式锁
4. 获取锁成功后提交到 Worker Pool
5. Worker Pool 异步执行任务
```

### 2.2 Worker Pool

**职责**：
- 管理 Goroutine 池
- 控制并发执行数量
- 防止 Goroutine 泄漏

**设计要点**：
```go
type WorkerPool struct {
    workers   int              // Worker 数量
    jobQueue  chan Job         // 任务队列
    wg        sync.WaitGroup   // 等待所有 Worker 结束
    ctx       context.Context  // 控制生命周期
    cancel    context.CancelFunc
}
```

**优势**：
- ✅ 固定数量的 Goroutine，避免无限制创建
- ✅ 任务队列缓冲，削峰填谷
- ✅ 优雅关闭，等待所有任务完成
- ✅ Panic 恢复，防止单个任务崩溃影响整体

### 2.3 执行器（Executor）

**职责**：
- 执行具体的任务逻辑
- 处理任务失败和重试
- 触发 DAG 子任务

**执行流程**：
```
1. 更新任务状态为 Running
2. 执行任务（带重试）
3. 记录执行日志
4. 如果成功，触发 DAG 子任务
5. 如果失败且超过最大重试次数，加入死信队列
6. 更新任务最终状态
```

### 2.4 重试机制（Retry Strategy）

**指数退避算法**：
```
backoff = initialInterval × (multiplier ^ retryCount)
```

**示例**：
- 初始间隔：1 秒
- 倍数：2
- 最大间隔：300 秒

重试序列：1s → 2s → 4s → 8s → 16s → 32s → 64s → 128s → 256s → 300s

**优势**：
- ✅ 避免瞬时故障导致的任务失败
- ✅ 减少对下游服务的冲击
- ✅ 提升系统稳定性

### 2.5 DAG 任务编排

**核心功能**：
1. **添加依赖**：定义任务之间的依赖关系
2. **环检测**：防止循环依赖（DFS 算法）
3. **拓扑排序**：计算任务执行顺序（Kahn 算法）
4. **触发子任务**：父任务完成后自动触发子任务

**环检测算法（DFS）**：
```go
func (d *DAG) checkCycle(ctx, parentID, childID) error {
    visited := make(map[string]bool)
    return d.dfs(ctx, childID, parentID, visited)
}
```

**拓扑排序算法（Kahn）**：
```go
1. 计算所有节点的入度
2. 将入度为 0 的节点加入队列
3. 从队列中取出节点，将其邻接节点的入度减 1
4. 重复步骤 3，直到队列为空
5. 如果处理的节点数 != 总节点数，说明存在环
```

## 3. 分布式设计

### 3.1 分布式锁（Redis）

**实现**：
```go
// 获取锁
success := redis.SetNX(ctx, lockKey, nodeID, expireTime)

// 释放锁
redis.Del(ctx, lockKey)
```

**特点**：
- ✅ 原子操作，保证互斥
- ✅ 自动过期，防止死锁
- ✅ 节点标识，方便追踪

### 3.2 Leader 选举

**机制**：
- 所有节点定期尝试获取 Leader 锁
- 获取成功的节点成为 Leader
- Leader 定期续期
- Leader 挂掉后，锁自动过期，其他节点竞选

**实现**：
```go
success := redis.SetNX(ctx, "scheduler:leader:lock", nodeID, 30s)
if success {
    // 成为 Leader
    isLeader = true
    db.SetLeader(ctx, nodeID)
} else {
    // 成为 Follower
    isLeader = false
}
```

### 3.3 心跳机制

**流程**：
1. 每个节点定期发送心跳（默认 5 秒）
2. 更新数据库中的心跳时间
3. Leader 节点检测超时节点（默认 15 秒）
4. 标记超时节点为 Inactive
5. 重新分配超时节点的任务

**数据结构**：
```sql
CREATE TABLE node_heartbeat (
    node_id VARCHAR(128) PRIMARY KEY,
    ip VARCHAR(64),
    status VARCHAR(32),
    is_leader BOOLEAN,
    last_heartbeat TIMESTAMP
);
```

## 4. 数据库设计

### 4.1 任务表（tasks）

| 字段 | 类型 | 说明 |
|------|------|------|
| task_id | VARCHAR(64) | 任务唯一标识 |
| name | VARCHAR(255) | 任务名称 |
| type | VARCHAR(32) | 任务类型 |
| status | VARCHAR(32) | 任务状态 |
| retry_count | INT | 当前重试次数 |
| max_retry | INT | 最大重试次数 |
| next_run_time | TIMESTAMP | 下次执行时间 |
| executed_node | VARCHAR(128) | 执行节点 |

### 4.2 任务日志表（task_logs）

| 字段 | 类型 | 说明 |
|------|------|------|
| task_id | VARCHAR(64) | 任务 ID |
| execution_id | VARCHAR(64) | 执行 ID |
| status | VARCHAR(32) | 执行状态 |
| duration_ms | BIGINT | 执行耗时 |
| error_msg | TEXT | 错误信息 |

### 4.3 任务依赖表（task_dependencies）

| 字段 | 类型 | 说明 |
|------|------|------|
| parent_task_id | VARCHAR(64) | 父任务 ID |
| child_task_id | VARCHAR(64) | 子任务 ID |

### 4.4 死信队列表（dead_letter_queue）

| 字段 | 类型 | 说明 |
|------|------|------|
| task_id | VARCHAR(64) | 任务 ID |
| error_msg | TEXT | 失败原因 |
| retry_count | INT | 已重试次数 |
| task_data | TEXT | 任务数据 |

## 5. 性能优化

### 5.1 并发控制

- **Worker Pool**：限制并发 Goroutine 数量
- **任务队列**：缓冲待执行任务
- **优先级队列**：高优先级任务优先执行

### 5.2 数据库优化

- **索引优化**：在 status、next_run_time、task_id 等字段建立索引
- **批量查询**：一次查询多个任务
- **连接池**：复用数据库连接

### 5.3 缓存优化

- **Redis 缓存**：缓存热点任务
- **本地缓存**：减少 Redis 访问

## 6. 容错设计

### 6.1 任务级容错

- **最大重试次数**：防止无限重试
- **指数退避**：避免雪崩
- **死信队列**：记录最终失败的任务

### 6.2 节点级容错

- **心跳检测**：及时发现故障节点
- **任务转移**：故障节点的任务自动转移
- **Leader 重选**：Leader 故障后自动重选

### 6.3 系统级容错

- **分布式锁超时**：防止死锁
- **Panic 恢复**：防止单个任务崩溃影响整体
- **优雅关闭**：保证任务执行完成

## 7. 监控指标

### 7.1 任务指标

- 任务总数
- 成功任务数
- 失败任务数
- 成功率
- 平均执行时长

### 7.2 系统指标

- 活跃节点数
- Worker 池队列长度
- 死信队列大小
- 分布式锁持有情况

### 7.3 性能指标

- 任务吞吐量（TPS）
- 任务延迟（P50, P99）
- 资源使用率（CPU, 内存）

## 8. 部署架构

```
┌─────────────────────────────────────────────────────────┐
│                      Load Balancer                      │
└─────────────────────────────────────────────────────────┘
                           │
        ┌──────────────────┼──────────────────┐
        │                  │                  │
    ┌───▼───┐         ┌───▼───┐         ┌───▼───┐
    │ Node1 │         │ Node2 │         │ Node3 │
    │Leader │         │Follower│        │Follower│
    └───┬───┘         └───┬───┘         └───┬───┘
        │                  │                  │
        └──────────────────┼──────────────────┘
                           │
        ┌──────────────────┼──────────────────┐
        │                  │                  │
    ┌───▼────┐        ┌───▼────┐
    │ MySQL  │        │ Redis  │
    └────────┘        └────────┘
```

## 9. 未来规划

- [ ] 支持更多任务类型（HTTP 回调、消息队列等）
- [ ] 实现任务可视化界面
- [ ] 集成 Prometheus 监控
- [ ] 支持分布式链路追踪
- [ ] 动态调整 Worker 池大小
- [ ] 支持任务优先级动态调整
