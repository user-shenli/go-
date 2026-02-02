 测试 API 文档导出
Write-Host "========================================"
Write-Host "测试 API 文档导出"
Write-Host "========================================"
Write-Host ""

Set-Location $PSScriptRoot

Write-Host "[1/2] 检查服务是否运行..."
try {
    $response = Invoke-WebRequest -Uri "http://localhost:8080/api/v1/health" -UseBasicParsing -ErrorAction Stop
    Write-Host "✓ 服务正在运行" -ForegroundColor Green
} catch {
    Write-Host "[错误] 服务未运行！" -ForegroundColor Red
    Write-Host ""
    Write-Host "请先启动服务:"
    Write-Host "  go run cmd/server/main.go"
    Write-Host ""
    pause
    exit 1
}

Write-Host ""
Write-Host "[2/2] 导出 API 文档..."
try {
    Invoke-WebRequest -Uri "http://localhost:8080/api/v1/docs/openapi" -OutFile "test-api.json" -UseBasicParsing
    Write-Host "✓ 导出成功！" -ForegroundColor Green
    Write-Host ""
    Write-Host "文档内容预览:"
    Get-Content "test-api.json" | Write-Host
    Write-Host ""
    Write-Host "========================================"
    Write-Host "✓ 测试通过！" -ForegroundColor Green
    Write-Host "========================================"
    Write-Host ""
    Write-Host "文件已保存到: test-api.json"
    Write-Host "可以手动导入到 Apifox"
} catch {
    Write-Host "✗ 导出失败" -ForegroundColor Red
    Write-Host $_.Exception.Message
}

Write-Host ""
pause
