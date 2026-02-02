@echo off
chcp 65001 >nul
echo ========================================
echo 测试 API 文档导出
echo ========================================
echo.

cd /d "%~dp0"

echo [1/2] 检查服务是否运行...
curl -s http://localhost:8080/api/v1/health >nul 2>&1
if %errorlevel% neq 0 (
    echo [错误] 服务未运行！
    echo.
    echo 请先启动服务:
    echo   go run cmd/server/main.go
    echo.
    pause
    exit /b 1
)
echo ✓ 服务正在运行

echo.
echo [2/2] 导出 API 文档...
curl -s -o test-api.json http://localhost:8080/api/v1/docs/openapi

if exist "test-api.json" (
    echo ✓ 导出成功！
    echo.
    echo 文档内容预览:
    type test-api.json
    echo.
    echo ========================================
    echo ✓ 测试通过！
    echo ========================================
    echo.
    echo 文件已保存到: test-api.json
    echo 可以手动导入到 Apifox
) else (
    echo ✗ 导出失败
)

echo.
pause
