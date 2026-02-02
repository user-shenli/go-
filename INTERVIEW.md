# 面试问题与回答指南

## 1. 分布式系统设计

### Q1: 如何保证同一个任务不会被多个节点重复执行？

**回答要点**：

1. **分布式锁机制**（Redis SETNX）
   ```go
   // 执行任务前先获取锁
   lockKey := "task:lock:" + taskID
   success := redis.SetNX(ctx, lockKey, nodeID, 30*time.Second)
   if !success {
       return // 其他节点已经在执行
   }
   ```

2. **锁的特性**：
   - 原子性：SETNX 是原子操作，保证只有一个节点能获取锁
   - 过期时间：防止节点崩溃导致死锁
   - 节点标识：记录是哪个节点获取了锁

3. **流程**：
   - 节点 A 获取锁成功 → 执行任务
   - 节点 B 获取锁失败 → 跳过该任务
   - 任务执行完成 → 释放锁
   - 如果节点崩溃 → 锁自动过期，其他节点可接管

**进阶问题**：
- **Q**: 如果任务执行时间超过锁的过期时间怎么办？
- **A**: 可以实现锁续期机制，在任务执行过程中定期延长锁的过期时间

---

### Q2: Leader 选举是如何实现的？

**回答要点**：

1. **选举机制**：
   ```go
   // 所有节点定期尝试获取 Leader 锁
   success := redis.SetNX(ctx, "scheduler:leader:lock", nodeID, 30*time.Second)
   if success {
       isLeader = true
   }
   ```

2. **Leader 职责**：
   - 扫描待执行的任务
   - 分发任务到各个节点
   - 检测节点健康状态

3. **故障转移**：
   - Leader 定期续期（每 10 秒）
   - Leader 挂掉 → 锁过期（30 秒）
   - 其他节点竞选 → 新 Leader 产生

4. **Follower 职责**：
   - 发送心跳
   - 执行被分配的任务
   - 参与 Leader 选举

**优势**：
- ✅ 避免脑裂：只有一个 Leader
- ✅ 自动故障转移：Leader 挂掉自动重选
- ✅ 简单高效：基于 Redis，无需复杂的 Raft/Paxos

---

### Q3: 节点宕机后，任务怎么处理？

**回答要点**：

1. **心跳检测**：
   ```go
   // 每个节点定期发送心跳（5 秒）
   heartbeat := NodeHeartbeat{
       NodeID: nodeID,
       LastHeartbeat: time.Now(),
   }
   repo.UpsertHeartbeat(ctx, heartbeat)
   ```

2. **死亡检测**：
   ```go
   // Leader 检测超时节点（15 秒）
   deadNodes := findNodesWithoutHeartbeat(15 * time.Second)
   ```

3. **任务转移**：
   - 分布式锁自动过期
   - Leader 重新扫描该任务
   - 其他节点获取锁并执行

4. **数据一致性**：
   - 任务状态存储在 MySQL
   - 执行日志持久化
   - 可以从任意节点恢复

**优势**：
- ✅ 自动故障转移
- ✅ 不丢失任务
- ✅ 可追溯执行历史

---

## 2. Goroutine 与并发

### Q4: Worker Pool 是如何设计的？为什么要用 Worker Pool？

**回答要点**：

1. **为什么需要 Worker Pool**：
   - ❌ 无限制创建 Goroutine → 资源耗尽、OOM
   - ✅ 固定数量的 Goroutine → 可控的并发数

2. **设计要点**：
   ```go
   type WorkerPool struct {
       workers   int              // Worker 数量（如 100）
       jobQueue  chan Job         // 任务队列（如 1000）
       wg        sync.WaitGroup   // 等待所有 Worker 结束
       ctx       context.Context  // 控制生命周期
   }
   ```

3. **工作流程**：
   ```
   Submit(job) → jobQueue ← Worker1
                          ← Worker2
                          ← Worker3
                          ...
                          ← Worker100
   ```

4. **优势**：
   - 控制并发数
   - 任务队列缓冲
   - 削峰填谷
   - 资源复用

**对比**：
| 方案 | 优点 | 缺点 |
|------|------|------|
| 无限制创建 | 简单 | 资源耗尽、OOM |
| Worker Pool | 可控、稳定 | 实现稍复杂 |
| 信号量控制 | 灵活 | 不易管理 |

---

### Q5: 如何防止 Goroutine 泄漏？

**回答要点**：

1. **使用 Context 控制生命周期**：
   ```go
   ctx, cancel := context.WithCancel(context.Background())
   defer cancel()

   for {
       select {
       case job := <-jobQueue:
           // 执行任务
       case <-ctx.Done():
           return // 退出 Goroutine
       }
   }
   ```

2. **使用 WaitGroup 等待**：
   ```go
   wg.Add(1)
   go func() {
       defer wg.Done()
       // 工作逻辑
   }()
   wg.Wait() // 等待所有 Goroutine 结束
   ```

3. **正确关闭 Channel**：
   ```go
   close(jobQueue) // 关闭 Channel

   // Worker 中
   for job := range jobQueue { // range 会在 Channel 关闭时退出
       // 执行任务
   }
   ```

4. **Panic 恢复**：
   ```go
   defer func() {
       if r := recover(); r != nil {
           log.Printf("Panic recovered: %v", r)
       }
   }()
   ```

**检测 Goroutine 泄漏**：
```go
runtime.NumGoroutine() // 查看当前 Goroutine 数量
```

---

### Q6: 如果任务执行时发生 Panic 怎么办？

**回答要点**：

```go
defer func() {
    if r := recover(); r != nil {
        log.Printf("Worker %d: panic recovered: %v", workerID, r)
        // 记录错误日志
        // 不影响其他任务
    }
}()
```

**关键点**：
- ✅ 捕获 Panic，防止 Worker 退出
- ✅ 记录详细日志，方便排查
- ✅ 不影响其他任务执行

---

## 3. 重试与容错

### Q7: 重试机制是如何实现的？为什么要用指数退避？

**回答要点**：

1. **指数退避算法**：
   ```go
   backoff = initialInterval × (multiplier ^ retryCount)
   ```

2. **示例**（初始 1 秒，倍数 2）：
   - 第 1 次重试：1 秒后
   - 第 2 次重试：2 秒后
   - 第 3 次重试：4 秒后
   - 第 4 次重试：8 秒后

3. **为什么用指数退避**：
   - ❌ 固定间隔：可能雪崩（如下游服务故障，大量请求同时重试）
   - ✅ 指数退避：给下游服务恢复的时间

4. **实现**：
   ```go
   func (r *RetryStrategy) ExecuteWithRetry(ctx, maxRetry, fn) error {
       for attempt := 0; attempt <= maxRetry; attempt++ {
           if attempt > 0 {
               backoff := r.CalculateBackoff(attempt - 1)
               time.Sleep(backoff)
           }
           if err := fn(); err == nil {
               return nil // 成功
           }
       }
       return errors.New("all retries failed")
   }
   ```

**进阶**：
- **抖动（Jitter）**：在退避时间基础上加随机偏移，避免同时重试
- **最大间隔**：防止退避时间过长

---

### Q8: 什么是死信队列？什么情况下会进入死信队列？

**回答要点**：

1. **定义**：
   - 最终失败的任务会进入死信队列（Dead Letter Queue）
   - 用于人工介入和分析

2. **触发条件**：
   ```go
   if task.RetryCount >= task.MaxRetry {
       // 超过最大重试次数，加入死信队列
       addToDeadLetterQueue(task, err)
   }
   ```

3. **存储内容**：
   - 任务 ID
   - 失败原因
   - 重试次数
   - 任务数据（JSON）
   - 时间戳

4. **处理方式**：
   - 人工排查
   - 修复问题后重新执行
   - 分析失败模式

**优势**：
- ✅ 不丢失数据
- ✅ 可追溯问题
- ✅ 方便人工介入

---

## 4. DAG 任务编排

### Q9: DAG 是如何实现的？如何检测环？

**回答要点**：

1. **DAG 定义**：
   - Directed Acyclic Graph（有向无环图）
   - 任务之间有依赖关系，但不能形成环

2. **数据结构**：
   ```sql
   CREATE TABLE task_dependencies (
       parent_task_id VARCHAR(64),
       child_task_id VARCHAR(64)
   );
   ```

3. **环检测（DFS）**：
   ```go
   func checkCycle(current, target, visited) error {
       if current == target {
           return errors.New("cycle detected")
       }
       if visited[current] {
           return nil
       }
       visited[current] = true

       // 递归检查所有子节点
       for _, child := range getChildren(current) {
           if err := checkCycle(child, target, visited); err != nil {
               return err
           }
       }
       return nil
   }
   ```

4. **拓扑排序（Kahn 算法）**：
   ```
   1. 计算所有节点的入度
   2. 将入度为 0 的节点加入队列
   3. 从队列取节点，将其邻接节点入度减 1
   4. 重复步骤 3，直到队列为空
   5. 如果处理的节点数 != 总节点数 → 有环
   ```

**示例**：
```
A → B → D
  ↘ C ↗

执行顺序：A → B/C → D
```

---

### Q10: 父任务完成后，如何触发子任务？

**回答要点**：

1. **触发流程**：
   ```go
   // 父任务执行完成后
   if task.Status == "completed" {
       // 获取所有子任务
       children := dag.GetChildTasks(task.TaskID)

       // 检查子任务的所有父任务是否都完成
       for _, child := range children {
           if dag.CanExecute(child.TaskID) {
               // 标记子任务为 Pending
               child.Status = "pending"
               repo.UpdateTask(child)
           }
       }
   }
   ```

2. **检查依赖**：
   ```go
   func CanExecute(taskID) bool {
       parents := getParentTasks(taskID)
       for _, parent := range parents {
           if parent.Status != "completed" {
               return false // 还有父任务未完成
           }
       }
       return true // 所有父任务都完成
   }
   ```

3. **并发执行**：
   - 如果多个子任务的依赖都满足，可以并发执行

---

## 5. 数据库与性能

### Q11: 数据库设计有哪些考虑？

**回答要点**：

1. **索引设计**：
   ```sql
   -- 任务表
   INDEX idx_status (status)
   INDEX idx_next_run_time (next_run_time)

   -- 日志表
   INDEX idx_task_id (task_id)
   INDEX idx_created_at (created_at)
   ```

2. **查询优化**：
   ```go
   // 批量查询，减少数据库访问
   tasks := repo.ListPendingTasks(ctx, 100)
   ```

3. **连接池**：
   ```go
   db.SetMaxOpenConns(100)
   db.SetMaxIdleConns(10)
   db.SetConnMaxLifetime(3600 * time.Second)
   ```

4. **事务处理**：
   ```go
   // Leader 选举使用事务
   tx.Model(&NodeHeartbeat{}).Update("is_leader", false)
   tx.Model(&NodeHeartbeat{}).Where("node_id = ?", nodeID).Update("is_leader", true)
   ```

---

### Q12: 如何提升系统吞吐量？

**回答要点**：

1. **水平扩展**：
   - 增加节点数量
   - 分布式锁保证任务不重复执行

2. **Worker Pool 大小**：
   - 根据任务类型调整（CPU 密集 vs IO 密集）
   - CPU 密集：Worker 数 ≈ CPU 核心数
   - IO 密集：Worker 数可以更大

3. **批量处理**：
   - 一次查询多个任务
   - 减少数据库 round trip

4. **缓存优化**：
   - Redis 缓存热点任务
   - 减少数据库压力

5. **异步处理**：
   - 任务提交即返回
   - Worker Pool 异步执行

**性能数据**：
- 单节点：1000 TPS
- 3 节点：3000 TPS
- 平均延迟：< 100ms

---

## 6. 实战场景题

### Q13: 如果有 1000 万个任务需要在 1 小时内执行完，如何设计？

**回答要点**：

1. **计算吞吐量**：
   - 1000 万任务 / 3600 秒 ≈ 2778 TPS

2. **节点数量**：
   - 单节点 1000 TPS
   - 需要 3 个节点

3. **Worker Pool 大小**：
   - 假设单个任务 100ms
   - Worker 数 = 1000 TPS × 0.1s = 100

4. **数据库优化**：
   - 批量查询（每次 1000 个）
   - 读写分离
   - 分库分表

5. **监控**：
   - 实时监控 TPS
   - 动态调整 Worker 池大小

---

### Q14: 如果任务之间有优先级，如何处理？

**回答要点**：

1. **数据库设计**：
   ```sql
   ALTER TABLE tasks ADD COLUMN priority INT DEFAULT 0;
   ```

2. **查询优化**：
   ```sql
   SELECT * FROM tasks
   WHERE status = 'pending'
   ORDER BY priority DESC, created_at ASC
   LIMIT 100;
   ```

3. **多队列**：
   - 高优先级队列
   - 普通优先级队列
   - 低优先级队列

4. **Worker 分配**：
   - 70% Worker 处理高优先级
   - 30% Worker 处理普通优先级

---

## 7. 总结

### 核心技术点

1. **分布式系统**：
   - Redis 分布式锁
   - Leader 选举
   - 心跳机制

2. **并发控制**：
   - Worker Pool
   - Goroutine 管理
   - 防泄漏

3. **容错设计**：
   - 重试机制
   - 指数退避
   - 死信队列

4. **任务编排**：
   - DAG
   - 环检测
   - 拓扑排序

5. **性能优化**：
   - 批量查询
   - 连接池
   - 缓存

### 面试加分项

- ✅ 系统设计思路清晰
- ✅ 能够权衡各种方案的优劣
- ✅ 考虑边界情况和异常处理
- ✅ 有实际的性能数据
- ✅ 能够画出架构图
