#!/bin/bash

# 任务调度平台启动脚本

echo "=========================================="
echo "任务调度平台 - 启动脚本"
echo "=========================================="

# 检查 Docker Compose 是否安装
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose 未安装，请先安装 Docker Compose"
    exit 1
fi

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo "❌ Go 未安装，请先安装 Go 1.21+"
    exit 1
fi

echo ""
echo "1. 启动 MySQL 和 Redis..."
docker-compose up -d

echo ""
echo "2. 等待数据库初始化..."
sleep 10

echo ""
echo "3. 检查服务状态..."
docker-compose ps

echo ""
echo "4. 下载 Go 依赖..."
go mod download

echo ""
echo "5. 启动任务调度器..."
go run cmd/server/main.go

echo ""
echo "=========================================="
echo "✓ 启动完成"
echo "=========================================="
