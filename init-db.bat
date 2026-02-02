@echo off
chcp 65001 >nul
echo ==========================================
echo 初始化数据库
echo ==========================================
echo.

echo 请输入 MySQL root 密码：
set /p password=

echo.
echo 正在初始化数据库...
mysql -u root -p%password% < scripts\schema.sql

if %errorlevel% equ 0 (
    echo.
    echo ✓ 数据库初始化成功！
    echo.
    echo 接下来请：
    echo   1. 编辑 configs/config.yaml，修改 MySQL 密码
    echo   2. 运行项目: go run cmd\server\main.go
) else (
    echo.
    echo ❌ 数据库初始化失败，请检查：
    echo   - MySQL 是否已安装并运行
    echo   - 密码是否正确
)

echo.
pause
