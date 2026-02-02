# 自动导出并上传到 Apifox（无需 Swagger 注释）

Write-Host "========================================"
Write-Host "自动导出 API 到 Apifox（零配置）"
Write-Host "========================================"
Write-Host ""

Set-Location (Split-Path $PSScriptRoot -Parent)

# 检查服务是否运行
Write-Host "[1/3] 检查服务状态..."
try {
    $response = Invoke-WebRequest -Uri "http://localhost:8080/api/v1/health" -UseBasicParsing -ErrorAction Stop
    Write-Host "✓ 服务正在运行" -ForegroundColor Green
} catch {
    Write-Host "[提示] 服务未运行，正在启动..." -ForegroundColor Yellow
    Start-Process -FilePath "go" -ArgumentList "run", "cmd/server/main.go" -NoNewWindow
    Start-Sleep -Seconds 5
}

# 导出 API 文档
Write-Host ""
Write-Host "[2/3] 从运行中的服务导出 API 文档..."
try {
    Invoke-WebRequest -Uri "http://localhost:8080/api/v1/docs/openapi" -OutFile "api-export.json" -UseBasicParsing
    Write-Host "✓ API 文档已导出到 api-export.json" -ForegroundColor Green
} catch {
    Write-Host "[错误] 文档导出失败！" -ForegroundColor Red
    Write-Host "请确保服务正在运行: go run cmd/server/main.go"
    pause
    exit 1
}

# 读取 Apifox 配置
if (-not (Test-Path ".apifox.config")) {
    Write-Host ""
    Write-Host "[提示] 首次使用需要配置 Apifox" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "获取方法:"
    Write-Host "1. 登录 Apifox (https://app.apifox.com)"
    Write-Host "2. 打开项目 -> 项目设置 -> 复制【项目 ID】"
    Write-Host "3. 自动化 -> API Token -> 创建 Token"
    Write-Host ""
    $PROJECT_ID = Read-Host "请输入 Apifox 项目 ID"
    $API_TOKEN = Read-Host "请输入 Apifox API Token"

    "PROJECT_ID=$PROJECT_ID" | Out-File -FilePath ".apifox.config" -Encoding utf8
    "API_TOKEN=$API_TOKEN" | Out-File -FilePath ".apifox.config" -Append -Encoding utf8
    Write-Host ""
    Write-Host "✓ 配置已保存" -ForegroundColor Green
} else {
    $config = Get-Content ".apifox.config"
    foreach ($line in $config) {
        $parts = $line -split "=", 2
        if ($parts[0] -eq "PROJECT_ID") { $PROJECT_ID = $parts[1] }
        if ($parts[0] -eq "API_TOKEN") { $API_TOKEN = $parts[1] }
    }
}

# 上传到 Apifox
Write-Host ""
Write-Host "[3/3] 上传到 Apifox..."
Write-Host "项目 ID: $PROJECT_ID"
Write-Host ""

$headers = @{
    "Authorization" = "Bearer $API_TOKEN"
    "Content-Type" = "application/json"
    "X-Apifox-Version" = "2024-03-28"
}

try {
    $body = Get-Content "api-export.json" -Raw
    $response = Invoke-RestMethod -Uri "https://api.apifox.com/api/v1/projects/$PROJECT_ID/import-openapi" `
        -Method Post `
        -Headers $headers `
        -Body $body

    Write-Host ""
    Write-Host "========================================"
    Write-Host "✓ 完成！API 已同步到 Apifox" -ForegroundColor Green
    Write-Host "========================================"
    Write-Host ""
    Write-Host "项目地址: https://app.apifox.com/project/$PROJECT_ID"
    Write-Host ""
} catch {
    Write-Host ""
    Write-Host "[错误] 上传失败" -ForegroundColor Red
    Write-Host $_.Exception.Message
    Write-Host ""
    Write-Host "可以手动导入:"
    Write-Host "1. 打开 Apifox 项目"
    Write-Host "2. 点击【导入】->【OpenAPI】"
    Write-Host "3. 选择 api-export.json"
    pause
    exit 1
}

pause
