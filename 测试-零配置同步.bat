@echo off
REM 测试零配置自动同步功能

echo ========================================
echo 测试零配置自动同步到 Apifox
echo ========================================
echo.

cd /d "%~dp0"

echo [1/4] 编译检查...
go build cmd/server/main.go
if %errorlevel% neq 0 (
    echo [错误] 编译失败
    pause
    exit /b 1
)
echo ✓ 编译成功
del main.exe 2>nul

echo.
echo [2/4] 启动服务...
start /B go run cmd/server/main.go
timeout /t 5 >nul

echo.
echo [3/4] 测试 API 文档导出...
curl -s http://localhost:8080/api/v1/docs/openapi > test-export.json

if not exist "test-export.json" (
    echo [错误] API 导出失败
    echo 请检查服务是否启动成功
    pause
    exit /b 1
)

echo ✓ API 文档导出成功

echo.
echo [4/4] 检查文档内容...
findstr /C:"openapi" test-export.json >nul
if %errorlevel% equ 0 (
    echo ✓ 文档格式正确
) else (
    echo [错误] 文档格式错误
    type test-export.json
    del test-export.json
    pause
    exit /b 1
)

echo.
echo 导出的接口列表:
findstr /C:"/api/v1" test-export.json

del test-export.json

echo.
echo ========================================
echo ✓ 所有测试通过！
echo ========================================
echo.
echo 下一步:
echo 1. 服务正在运行（端口 8080）
echo 2. 运行同步脚本: scripts\auto-export-apifox.bat
echo 3. 首次使用需要输入 Apifox 项目 ID 和 Token
echo.
echo 详细说明: 零配置-自动同步Apifox.md
echo.
pause
