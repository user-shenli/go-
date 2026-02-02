#!/bin/bash
# 自动导出并上传到 Apifox（无需 Swagger 注释）

echo "========================================"
echo "自动导出 API 到 Apifox（零配置）"
echo "========================================"
echo ""

cd "$(dirname "$0")/.."

# 检查服务是否运行
echo "[1/3] 检查服务状态..."
if ! curl -s http://localhost:8080/api/v1/health > /dev/null 2>&1; then
    echo "[提示] 服务未运行，正在启动..."
    go run cmd/server/main.go &
    sleep 3
fi

# 导出 API 文档
echo ""
echo "[2/3] 从运行中的服务导出 API 文档..."
curl -s http://localhost:8080/api/v1/docs/openapi > api-export.json

if [ ! -f "api-export.json" ]; then
    echo "[错误] 文档导出失败！"
    echo "请确保服务正在运行: go run cmd/server/main.go"
    exit 1
fi

echo "✓ API 文档已导出到 api-export.json"

# 读取 Apifox 配置
if [ ! -f ".apifox.config" ]; then
    echo ""
    echo "[提示] 首次使用需要配置 Apifox"
    echo ""
    echo "获取方法:"
    echo "1. 登录 Apifox (https://app.apifox.com)"
    echo "2. 打开项目 → 项目设置 → 复制【项目 ID】"
    echo "3. 自动化 → API Token → 创建 Token"
    echo ""
    read -p "请输入 Apifox 项目 ID: " PROJECT_ID
    read -p "请输入 Apifox API Token: " API_TOKEN

    echo "PROJECT_ID=$PROJECT_ID" > .apifox.config
    echo "API_TOKEN=$API_TOKEN" >> .apifox.config
    echo ""
    echo "✓ 配置已保存"
else
    source .apifox.config
fi

# 上传到 Apifox
echo ""
echo "[3/3] 上传到 Apifox..."
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "https://api.apifox.com/api/v1/projects/$PROJECT_ID/import-openapi" \
  -H "Authorization: Bearer $API_TOKEN" \
  -H "Content-Type: application/json" \
  -H "X-Apifox-Version: 2024-03-28" \
  --data-binary "@api-export.json")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

if [ "$HTTP_CODE" != "200" ] && [ "$HTTP_CODE" != "201" ]; then
    echo ""
    echo "[错误] 上传失败"
    echo ""
    echo "可以手动导入:"
    echo "1. 打开 Apifox 项目"
    echo "2. 点击【导入】→【OpenAPI】"
    echo "3. 选择 api-export.json"
    exit 1
fi

echo ""
echo "========================================"
echo "✓ 完成！API 已同步到 Apifox"
echo "========================================"
echo ""
echo "项目地址: https://app.apifox.com/project/$PROJECT_ID"
echo ""
