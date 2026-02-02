# Makefile for Task Scheduler

.PHONY: help build run test clean deps init-db

# 默认目标
help:
	@echo "Task Scheduler - Makefile Commands"
	@echo ""
	@echo "Available commands:"
	@echo "  make deps      - Download Go dependencies"
	@echo "  make build     - Build the application"
	@echo "  make run       - Run the application"
	@echo "  make test      - Run tests"
	@echo "  make clean     - Clean build artifacts"
	@echo "  make init-db   - Initialize database schema"
	@echo ""

# 下载依赖
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# 编译
build:
	@echo "Building application..."
	go build -o bin/scheduler cmd/server/main.go

# 运行
run:
	@echo "Running application..."
	go run cmd/server/main.go

# 测试
test:
	@echo "Running tests..."
	go test -v ./...

# 清理
clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -rf logs/

# 初始化数据库（需要先配置 MySQL 连接）
init-db:
	@echo "Initializing database..."
	mysql -u root -p < scripts/schema.sql

# 格式化代码
fmt:
	@echo "Formatting code..."
	go fmt ./...

# 代码检查
lint:
	@echo "Running linter..."
	golangci-lint run

# 运行多个节点（用于测试分布式功能）
run-multi:
	@echo "Starting multiple nodes..."
	@go run cmd/server/main.go & \
	go run cmd/server/main.go & \
	go run cmd/server/main.go

# 自动导出并上传到 Apifox（无需注释）
export-apifox:
	@echo "Auto-exporting API to Apifox..."
	@bash scripts/auto-export-apifox.sh || scripts\auto-export-apifox.bat
