#!/bin/bash

# API 测试脚本

BASE_URL="http://localhost:8080/api/v1"

echo "=========================================="
echo "Task Scheduler API 测试"
echo "=========================================="

# 1. 健康检查
echo ""
echo "1. 健康检查..."
curl -s ${BASE_URL}/health | jq .

# 2. 创建即时任务
echo ""
echo "2. 创建即时任务..."
TASK1=$(curl -s -X POST ${BASE_URL}/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试即时任务",
    "type": "immediate",
    "params": "{\"test\":\"data\"}",
    "max_retry": 3
  }' | jq -r '.task.task_id')

echo "创建任务 ID: ${TASK1}"

# 3. 创建延时任务
echo ""
echo "3. 创建延时任务..."
TASK2=$(curl -s -X POST ${BASE_URL}/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试延时任务",
    "type": "delay",
    "delay_seconds": 10,
    "params": "{\"delay\":true}"
  }' | jq -r '.task.task_id')

echo "创建任务 ID: ${TASK2}"

# 4. 创建定时任务
echo ""
echo "4. 创建定时任务..."
TASK3=$(curl -s -X POST ${BASE_URL}/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试定时任务",
    "type": "cron",
    "cron_expr": "0 */5 * * * *"
  }' | jq -r '.task.task_id')

echo "创建任务 ID: ${TASK3}"

# 等待任务执行
echo ""
echo "等待 3 秒让任务执行..."
sleep 3

# 5. 查询任务
echo ""
echo "5. 查询任务 ${TASK1}..."
curl -s ${BASE_URL}/tasks/${TASK1} | jq .

# 6. 查看任务日志
echo ""
echo "6. 查看任务日志..."
curl -s ${BASE_URL}/tasks/${TASK1}/logs | jq .

# 7. 创建 DAG 依赖任务
echo ""
echo "7. 创建 DAG 任务依赖..."
TASK_A=$(curl -s -X POST ${BASE_URL}/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "任务 A",
    "type": "immediate"
  }' | jq -r '.task.task_id')

TASK_B=$(curl -s -X POST ${BASE_URL}/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "任务 B (依赖 A)",
    "type": "immediate"
  }' | jq -r '.task.task_id')

echo "任务 A ID: ${TASK_A}"
echo "任务 B ID: ${TASK_B}"

# 添加依赖关系
curl -s -X POST ${BASE_URL}/dependencies \
  -H "Content-Type: application/json" \
  -d "{
    \"parent_task_id\": \"${TASK_A}\",
    \"child_task_id\": \"${TASK_B}\"
  }" | jq .

# 8. 暂停任务
echo ""
echo "8. 暂停任务 ${TASK3}..."
curl -s -X POST ${BASE_URL}/tasks/${TASK3}/pause | jq .

# 9. 恢复任务
echo ""
echo "9. 恢复任务 ${TASK3}..."
curl -s -X POST ${BASE_URL}/tasks/${TASK3}/resume | jq .

# 10. 查看统计信息
echo ""
echo "10. 查看统计信息..."
curl -s ${BASE_URL}/statistics | jq .

# 11. 删除任务
echo ""
echo "11. 删除任务 ${TASK3}..."
curl -s -X DELETE ${BASE_URL}/tasks/${TASK3} | jq .

echo ""
echo "=========================================="
echo "API 测试完成"
echo "=========================================="
