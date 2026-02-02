#!/bin/bash

# 性能测试脚本

BASE_URL="http://localhost:8080/api/v1"
TASK_COUNT=1000

echo "=========================================="
echo "任务调度平台 - 性能测试"
echo "=========================================="
echo "测试任务数量: ${TASK_COUNT}"
echo ""

# 创建任务
echo "1. 创建 ${TASK_COUNT} 个测试任务..."
START_TIME=$(date +%s)

for i in $(seq 1 ${TASK_COUNT}); do
    curl -s -X POST ${BASE_URL}/tasks \
      -H "Content-Type: application/json" \
      -d "{
        \"name\": \"性能测试任务-${i}\",
        \"type\": \"immediate\",
        \"params\": \"{\\\"test_id\\\":${i}}\",
        \"max_retry\": 1
      }" > /dev/null &

    # 每 100 个任务打印一次进度
    if [ $((i % 100)) -eq 0 ]; then
        echo "  已创建 ${i} 个任务..."
    fi
done

# 等待所有任务创建完成
wait

END_TIME=$(date +%s)
CREATE_DURATION=$((END_TIME - START_TIME))

echo ""
echo "✓ 任务创建完成"
echo "  耗时: ${CREATE_DURATION} 秒"
echo "  创建速度: $((TASK_COUNT / CREATE_DURATION)) tasks/s"

# 等待任务执行
echo ""
echo "2. 等待任务执行（30 秒）..."
sleep 30

# 查看统计信息
echo ""
echo "3. 查看执行统计..."
curl -s ${BASE_URL}/statistics | jq .

echo ""
echo "=========================================="
echo "✓ 性能测试完成"
echo "=========================================="
