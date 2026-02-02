#!/bin/bash

# 示例任务脚本 - 演示各种功能

BASE_URL="http://localhost:8080/api/v1"

echo "=========================================="
echo "任务调度平台 - 功能演示"
echo "=========================================="

# 1. 创建即时任务
echo ""
echo "1️⃣ 创建即时任务"
TASK1=$(curl -s -X POST ${BASE_URL}/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "用户数据同步",
    "type": "immediate",
    "params": "{\"table\":\"users\",\"source\":\"db1\",\"target\":\"db2\"}",
    "max_retry": 3,
    "priority": 10
  }' | jq -r '.task.task_id')

echo "  ✓ 创建成功，任务 ID: ${TASK1}"

# 2. 创建延时任务
echo ""
echo "2️⃣ 创建延时任务（10 秒后执行）"
TASK2=$(curl -s -X POST ${BASE_URL}/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "订单超时取消",
    "type": "delay",
    "delay_seconds": 10,
    "params": "{\"order_id\":\"ORD-12345\",\"reason\":\"超时未支付\"}"
  }' | jq -r '.task.task_id')

echo "  ✓ 创建成功，任务 ID: ${TASK2}"

# 3. 创建定时任务
echo ""
echo "3️⃣ 创建定时任务（每 5 分钟执行一次）"
TASK3=$(curl -s -X POST ${BASE_URL}/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "每日报表生成",
    "type": "cron",
    "cron_expr": "0 */5 * * * *",
    "params": "{\"report_type\":\"daily\",\"format\":\"pdf\"}"
  }' | jq -r '.task.task_id')

echo "  ✓ 创建成功，任务 ID: ${TASK3}"

# 4. 创建 DAG 任务链
echo ""
echo "4️⃣ 创建 DAG 任务链（A → B → C）"

TASK_A=$(curl -s -X POST ${BASE_URL}/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "任务 A：数据提取",
    "type": "immediate",
    "params": "{\"step\":\"extract\",\"source\":\"database\"}"
  }' | jq -r '.task.task_id')

TASK_B=$(curl -s -X POST ${BASE_URL}/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "任务 B：数据转换",
    "type": "immediate",
    "params": "{\"step\":\"transform\",\"format\":\"json\"}"
  }' | jq -r '.task.task_id')

TASK_C=$(curl -s -X POST ${BASE_URL}/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "任务 C：数据加载",
    "type": "immediate",
    "params": "{\"step\":\"load\",\"target\":\"warehouse\"}"
  }' | jq -r '.task.task_id')

echo "  ✓ 任务 A ID: ${TASK_A}"
echo "  ✓ 任务 B ID: ${TASK_B}"
echo "  ✓ 任务 C ID: ${TASK_C}"

# 添加依赖关系
curl -s -X POST ${BASE_URL}/dependencies \
  -H "Content-Type: application/json" \
  -d "{\"parent_task_id\":\"${TASK_A}\",\"child_task_id\":\"${TASK_B}\"}" > /dev/null

curl -s -X POST ${BASE_URL}/dependencies \
  -H "Content-Type: application/json" \
  -d "{\"parent_task_id\":\"${TASK_B}\",\"child_task_id\":\"${TASK_C}\"}" > /dev/null

echo "  ✓ 依赖关系：A → B → C"

# 等待任务执行
echo ""
echo "⏳ 等待 5 秒让任务执行..."
sleep 5

# 5. 查看任务状态
echo ""
echo "5️⃣ 查看任务状态"
echo ""
echo "  任务 1（即时任务）："
curl -s ${BASE_URL}/tasks/${TASK1} | jq '.task | {name, type, status, retry_count}'

echo ""
echo "  任务 A（DAG 任务）："
curl -s ${BASE_URL}/tasks/${TASK_A} | jq '.task | {name, type, status}'

# 6. 查看执行日志
echo ""
echo "6️⃣ 查看执行日志（最近 5 条）"
curl -s ${BASE_URL}/tasks/${TASK1}/logs | jq '.logs[:5] | .[] | {status, duration_ms, created_at}'

# 7. 暂停和恢复任务
echo ""
echo "7️⃣ 暂停定时任务"
curl -s -X POST ${BASE_URL}/tasks/${TASK3}/pause | jq .

echo ""
echo "  恢复定时任务"
curl -s -X POST ${BASE_URL}/tasks/${TASK3}/resume | jq .

# 8. 查看统计信息
echo ""
echo "8️⃣ 查看系统统计信息"
curl -s ${BASE_URL}/statistics | jq .

echo ""
echo "=========================================="
echo "✓ 功能演示完成"
echo "=========================================="
echo ""
echo "提示："
echo "  - 查看任务: curl ${BASE_URL}/tasks/{task_id}"
echo "  - 查看日志: curl ${BASE_URL}/tasks/{task_id}/logs"
echo "  - 查看统计: curl ${BASE_URL}/statistics"
echo "  - 删除任务: curl -X DELETE ${BASE_URL}/tasks/{task_id}"
