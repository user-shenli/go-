@echo off
chcp 65001 >nul
echo ==========================================
echo 任务调度平台 - 启动脚本
echo ==========================================
echo.

:: 检查 Docker 是否运行
echo [1/5] 检查 Docker 状态...
docker ps >nul 2>&1
if %errorlevel% neq 0 (
    echo no Docker 未运行
    echo.
    echo 请选择以下方式之一：
    echo   方式1: 启动 Docker Desktop，然后重新运行此脚本
    echo   方式2: 手动安装 MySQL 和 Redis
    echo.
    echo 如果选择方式2，请按照以下步骤：
    echo   1. 安装 MySQL: https://dev.mysql.com/downloads/mysql/
    echo   2. 安装 Redis: https://github.com/microsoftarchive/redis/releases
    echo   3. 执行数据库脚本: mysql -u root -p ^< scripts\schema.sql
    echo   4. 运行项目: go run cmd\server\main.go
    echo.
    pause
    exit /b 1
)
echo ok Docker 运行中

:: 启动 MySQL 和 Redis
echo.
echo [2/5] 启动 MySQL 和 Redis 容器...
docker compose up -d
if %errorlevel% neq 0 (
    echo no 容器启动失败
    pause
    exit /b 1
)
echo ok 容器启动成功

:: 等待数据库初始化
echo.
echo [3/5] 等待数据库初始化（10秒）...
timeout /t 10 /nobreak >nul
echo ok 数据库初始化完成

:: 下载依赖
echo.
echo [4/5] 下载 Go 依赖...
go mod download
if %errorlevel% neq 0 (
    echo no依赖下载失败，请检查网络连接
    pause
    exit /b 1
)
echo ok 依赖下载完成

:: 启动项目
echo.
echo [5/5] 启动任务调度器...
echo ==========================================
echo.
go run cmd\server\main.go
pause
