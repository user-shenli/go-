# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a distributed task scheduling and execution platform built with Go. It supports three types of tasks:
- **Immediate tasks**: Execute immediately upon creation
- **Delay tasks**: Execute after a specified delay
- **Cron tasks**: Execute on a schedule using cron expressions

The system is designed for high concurrency with distributed coordination via Redis locks and leader election.

## Development Commands

### Basic Operations
```bash
# Download dependencies
make deps
# or
go mod download && go mod tidy

# Run the application
make run
# or
go run cmd/server/main.go

# Build binary
make build  # outputs to bin/scheduler

# Run tests
make test
# or
go test -v ./...

# Format code
make fmt
```

### Database Setup
```bash
# Start MySQL and Redis with Docker
docker-compose up -d

# Initialize database schema
make init-db
# or
mysql -u root -p < scripts/schema.sql

# Check container status
docker-compose ps

# View logs
docker-compose logs -f
```

### Multi-Node Testing
```bash
# Test distributed features with multiple nodes
make run-multi

# Or manually start multiple instances on different ports
# (modify configs/config.yaml port for each instance)
```

### Configuration
Edit `configs/config.yaml` to modify:
- Server port (default: 8080)
- MySQL connection details
- Redis connection details
- Worker pool size (default: 100)
- Task scan interval (default: 1s)
- Heartbeat settings
- Retry strategy parameters

## Architecture

### Layered Architecture (Top to Bottom)

**1. HTTP API Layer** (`internal/api/handler.go`)
- RESTful endpoints using Gin framework
- 9 endpoints for task management, logs, dependencies, and statistics

**2. Scheduler Layer** (`internal/scheduler/`)
- **scheduler.go**: Main orchestrator, scans pending tasks and dispatches to worker pool
- **leader_election.go**: Redis-based leader election (only leader dispatches tasks)
- **heartbeat.go**: Node health monitoring and dead node detection

**3. Worker Pool Layer** (`internal/worker/pool.go`)
- Fixed-size goroutine pool (configurable, default 100)
- Task queue with buffering (default 1000)
- Prevents goroutine leaks via context and WaitGroup
- Panic recovery per task

**4. Executor Layer** (`internal/executor/executor.go`)
- Executes task business logic
- Handles retry with exponential backoff (`internal/retry/retry.go`)
- Triggers DAG child tasks on completion
- Moves failed tasks to dead letter queue

**5. Data Layer**
- **Repository** (`internal/repository/`): Database operations via GORM
- **Models** (`internal/model/task.go`): Task, TaskLog, TaskDependency, DeadLetterQueue, NodeHeartbeat
- **MySQL**: Persistent storage for tasks and logs
- **Redis**: Distributed locks and leader election

### Critical Data Flow

**Task Creation → Execution:**
1. HTTP request creates task in MySQL (status: pending)
2. Leader node scans pending tasks (every 1s)
3. Leader acquires Redis distributed lock for task (key: `task:lock:{task_id}`)
4. Task submitted to worker pool job queue
5. Worker executes task via Executor
6. Executor updates task status, logs execution, triggers DAG children
7. Lock auto-expires (30s) or explicitly released

**Distributed Coordination:**
- **Leader election**: Redis key `scheduler:leader:lock` with SETNX (30s TTL)
- **Task locks**: Redis key `task:lock:{task_id}` ensures single execution
- **Heartbeat**: Nodes update MySQL `node_heartbeat` table every 5s
- **Dead node detection**: Leader checks for nodes without heartbeat >15s

### DAG Task Orchestration (`internal/dag/dag.go`)

**Key Operations:**
- **AddDependency**: Creates parent→child relationship with cycle detection (DFS)
- **CanExecute**: Checks if all parent tasks are completed
- **TriggerChildTasks**: Called by Executor after task completion
- **GetExecutionOrder**: Topological sort using Kahn's algorithm

**Cycle Detection**: DFS traversal starting from child, searching for parent
**Execution Flow**: When task completes, Executor queries DAG for ready children

### Retry Mechanism (`internal/retry/retry.go`)

**Exponential Backoff Formula:**
```
backoff = initialInterval × (multiplier ^ retryCount)
```
Default: 1s × (2 ^ attempt), capped at 300s

**Flow:**
1. Task fails → Executor increments retry_count
2. Calculate backoff delay
3. Re-execute after delay
4. If retry_count >= max_retry → Dead Letter Queue

## Key Design Patterns

### Repository Pattern
All database access goes through `internal/repository/TaskRepository`. The unified `Repository` struct embeds `TaskRepository` for easy access:
```go
repo := repository.NewRepository(db)
repo.CreateTask(ctx, task)  // via embedded TaskRepository
```

### Dependency Injection
Main function (`cmd/server/main.go`) constructs all components and injects dependencies:
```go
repo := repository.NewRepository(db)
dag := dag.NewDAG(repo.TaskRepository)
executor := executor.NewTaskExecutor(repo.TaskRepository, retryStrategy, dag, nodeID)
scheduler := scheduler.NewScheduler(cfg, repo.TaskRepository, redisClient, workerPool, nodeID)
```

### Job Interface Pattern
Worker pool uses `Job` interface for polymorphism:
```go
type Job interface {
    Execute(ctx context.Context) error
}
```
`TaskJob` wraps task execution logic.

### Context-Based Lifecycle
All goroutines use context for graceful shutdown:
- Worker pool: `ctx.Done()` signals workers to stop
- Scheduler: `cancel()` propagates shutdown
- WaitGroup ensures all goroutines finish before exit

## Database Schema

**Tables:**
- `tasks`: Main task table (task_id, name, type, status, cron_expr, delay_seconds, params, retry_count, next_run_time, etc.)
- `task_logs`: Execution logs (task_id, execution_id, status, duration_ms, error_msg)
- `task_dependencies`: DAG edges (parent_task_id, child_task_id)
- `dead_letter_queue`: Failed tasks (task_id, error_msg, retry_count, task_data)
- `node_heartbeat`: Cluster nodes (node_id, ip, status, is_leader, last_heartbeat)

**Key Indexes:**
- tasks: status, next_run_time, task_id
- task_logs: task_id, execution_id, created_at

## Common Modifications

### Adding New API Endpoint
1. Add handler function in `internal/api/handler.go`
2. Register route in `cmd/server/main.go` → `v1` router group
3. Restart service - API is auto-documented at `/api/v1/docs/openapi`
4. Run export script to sync to Apifox (optional)

**No Swagger annotations needed** - the system auto-generates documentation from routes

### Adding New Task Type
1. Add constant in `internal/model/task.go` (e.g., `TaskTypeWebhook`)
2. Implement execution logic in `internal/executor/executor.go` → `doExecute()` switch case
3. Update API validation in `internal/api/handler.go` → `CreateTaskRequest` binding

### Adjusting Worker Pool Size
Modify `configs/config.yaml`:
```yaml
worker:
  pool_size: 200  # increase for more concurrency
  queue_size: 2000  # increase buffer
```

### Changing Retry Strategy
Modify `configs/config.yaml`:
```yaml
retry:
  initial_interval: 2  # start at 2s
  max_interval: 600    # cap at 10 minutes
  multiplier: 3.0      # 2s → 6s → 18s → 54s...
```

### Testing Distributed Features
1. Start primary instance: `go run cmd/server/main.go`
2. Edit `configs/config.yaml` to change port to 8081
3. Start second instance: `go run cmd/server/main.go`
4. Observe logs: only one node shows "is now the LEADER"
5. Kill leader → observe failover in logs

## API Endpoints

All endpoints under `/api/v1`:
- `GET /health` - Health check
- `POST /tasks` - Create task
- `GET /tasks` - List tasks
- `GET /tasks/:id` - Get task details
- `DELETE /tasks/:id` - Delete task
- `POST /tasks/:id/pause` - Pause task
- `POST /tasks/:id/resume` - Resume task
- `GET /tasks/:id/logs` - Get execution logs
- `POST /dependencies` - Add DAG dependency
- `GET /statistics` - System statistics
- `GET /docs/openapi` - Auto-generated OpenAPI spec (no annotations needed)

**Testing with curl:**
```bash
# Create immediate task
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"name":"test","type":"immediate"}'

# Query task (use returned task_id)
curl http://localhost:8080/api/v1/tasks/{task_id}

# View logs
curl http://localhost:8080/api/v1/tasks/{task_id}/logs

# Statistics
curl http://localhost:8080/api/v1/statistics
```

**Import `postman_collection.json` into Postman/Apifox for full API testing.**

### Auto-Export to Apifox (Zero Configuration)

The system auto-generates API documentation without requiring Swagger annotations. Simply write code and export:

```bash
# Generate and export API docs (Windows)
生成API文档.bat

# Or use the complete export script
export-to-apifox.bat  # Windows
./scripts/auto-export-apifox.sh  # Linux/Mac
```

**How it works:**
1. Service analyzes all registered Gin routes at runtime
2. Auto-infers API descriptions, tags, and parameters from route patterns
3. Generates OpenAPI 3.0 spec at `/api/v1/docs/openapi`
4. Export script fetches and uploads to Apifox (or saves for manual import)

**Key file:** `internal/api/auto_export.go` - Contains route extraction and OpenAPI generation logic

## Troubleshooting

### Task Not Executing
1. Check task status: `curl http://localhost:8080/api/v1/tasks/{task_id}`
2. Verify node is leader: Look for "is now the LEADER" in logs
3. Check pending tasks query: `SELECT * FROM tasks WHERE status='pending'`
4. Verify Redis lock: `redis-cli GET task:lock:{task_id}`

### No Leader Elected
1. Check Redis connectivity: `redis-cli PING`
2. Verify Redis lock key: `redis-cli GET scheduler:leader:lock`
3. Check heartbeat table: `SELECT * FROM node_heartbeat`
4. Review leader election logs for errors

### Goroutine Leaks
- Worker pool uses context cancellation and WaitGroup
- On shutdown, `cancel()` is called → workers exit loop
- `wg.Wait()` ensures all workers finish before program exits
- Add goroutine count logging: `runtime.NumGoroutine()`

### Database Connection Issues
1. Verify MySQL is running: `docker-compose ps`
2. Check connection settings in `configs/config.yaml`
3. Test connection: `mysql -h localhost -u root -p`
4. Check GORM logs for SQL errors

## Project Goals

This is a portfolio/resume project demonstrating:
- Distributed systems design (leader election, distributed locks)
- High concurrency (goroutine pool, task queues)
- Complex algorithms (DAG, topological sort, cycle detection)
- Production patterns (retry, backoff, dead letter queue)
- RESTful API design
- Database design and optimization

Focus on these aspects when explaining or extending the system.
