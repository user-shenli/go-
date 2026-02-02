package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetOpenAPISpec 返回 OpenAPI 3.0 规范文档
func (h *Handler) GetOpenAPISpec(c *gin.Context) {
	spec := map[string]interface{}{
		"openapi": "3.0.0",
		"info": map[string]interface{}{
			"title":       "任务调度平台 API",
			"description": "分布式任务调度与执行平台的所有 API 接口",
			"version":     "1.0.0",
		},
		"servers": []map[string]interface{}{
			{
				"url":         "http://localhost:8080",
				"description": "本地开发环境",
			},
		},
		"paths": map[string]interface{}{
			"/api/v1/health": map[string]interface{}{
				"get": map[string]interface{}{
					"summary":     "健康检查",
					"description": "检查服务是否正常运行",
					"tags":        []string{"系统"},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "服务正常",
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"type": "object",
										"properties": map[string]interface{}{
											"status": map[string]interface{}{"type": "string"},
											"time":   map[string]interface{}{"type": "string"},
										},
									},
								},
							},
						},
					},
				},
			},
			"/api/v1/tasks": map[string]interface{}{
				"get": map[string]interface{}{
					"summary":     "获取任务列表",
					"description": "分页获取任务列表，支持按状态筛选",
					"tags":        []string{"任务管理"},
					"parameters": []map[string]interface{}{
						{
							"name":        "page",
							"in":          "query",
							"description": "页码，默认 1",
							"required":    false,
							"schema": map[string]interface{}{
								"type":    "integer",
								"default": 1,
							},
						},
						{
							"name":        "page_size",
							"in":          "query",
							"description": "每页数量，默认 20，最大 100",
							"required":    false,
							"schema": map[string]interface{}{
								"type":    "integer",
								"default": 20,
								"maximum": 100,
							},
						},
						{
							"name":        "status",
							"in":          "query",
							"description": "任务状态筛选",
							"required":    false,
							"schema": map[string]interface{}{
								"type": "string",
								"enum": []string{"pending", "running", "completed", "failed", "paused"},
							},
						},
					},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "成功返回任务列表",
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"type": "object",
										"properties": map[string]interface{}{
											"tasks": map[string]interface{}{
												"type": "array",
												"items": map[string]interface{}{
													"$ref": "#/components/schemas/Task",
												},
											},
											"pagination": map[string]interface{}{
												"$ref": "#/components/schemas/Pagination",
											},
										},
									},
								},
							},
						},
					},
				},
				"post": map[string]interface{}{
					"summary":     "创建任务",
					"description": "创建新的任务（即时/延时/定时）",
					"tags":        []string{"任务管理"},
					"requestBody": map[string]interface{}{
						"required": true,
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"required": []string{"name", "type"},
									"properties": map[string]interface{}{
										"name": map[string]interface{}{
											"type":        "string",
											"description": "任务名称",
										},
										"type": map[string]interface{}{
											"type":        "string",
											"description": "任务类型",
											"enum":        []string{"immediate", "delay", "cron"},
										},
										"cron_expr": map[string]interface{}{
											"type":        "string",
											"description": "Cron 表达式（cron 类型必填）",
										},
										"delay_seconds": map[string]interface{}{
											"type":        "integer",
											"description": "延时秒数（delay 类型必填）",
										},
										"params": map[string]interface{}{
											"type":        "string",
											"description": "任务参数（JSON 字符串）",
										},
										"max_retry": map[string]interface{}{
											"type":        "integer",
											"description": "最大重试次数",
											"default":     3,
										},
										"priority": map[string]interface{}{
											"type":        "integer",
											"description": "优先级（数值越大优先级越高）",
											"default":     0,
										},
										"timeout": map[string]interface{}{
											"type":        "integer",
											"description": "超时时间（秒）",
											"default":     300,
										},
									},
								},
								"examples": map[string]interface{}{
									"immediate": map[string]interface{}{
										"summary": "即时任务示例",
										"value": map[string]interface{}{
											"name":      "测试即时任务",
											"type":      "immediate",
											"params":    "{\"test\":\"data\"}",
											"max_retry": 3,
											"priority":  10,
										},
									},
									"delay": map[string]interface{}{
										"summary": "延时任务示例",
										"value": map[string]interface{}{
											"name":          "订单超时取消",
											"type":          "delay",
											"delay_seconds": 10,
											"params":        "{\"order_id\":\"12345\"}",
										},
									},
									"cron": map[string]interface{}{
										"summary": "定时任务示例",
										"value": map[string]interface{}{
											"name":      "每日报表",
											"type":      "cron",
											"cron_expr": "0 0 2 * * *",
											"params":    "{\"report_type\":\"daily\"}",
										},
									},
								},
							},
						},
					},
					"responses": map[string]interface{}{
						"201": map[string]interface{}{
							"description": "任务创建成功",
						},
					},
				},
			},
			"/api/v1/tasks/{id}": map[string]interface{}{
				"get": map[string]interface{}{
					"summary":     "查询单个任务",
					"description": "根据任务 ID 获取任务详情",
					"tags":        []string{"任务管理"},
					"parameters": []map[string]interface{}{
						{
							"name":        "id",
							"in":          "path",
							"description": "任务 ID",
							"required":    true,
							"schema": map[string]interface{}{
								"type": "string",
							},
						},
					},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "成功返回任务信息",
						},
						"404": map[string]interface{}{
							"description": "任务不存在",
						},
					},
				},
				"delete": map[string]interface{}{
					"summary":     "删除任务",
					"description": "根据任务 ID 删除任务",
					"tags":        []string{"任务管理"},
					"parameters": []map[string]interface{}{
						{
							"name":        "id",
							"in":          "path",
							"description": "任务 ID",
							"required":    true,
							"schema": map[string]interface{}{
								"type": "string",
							},
						},
					},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "删除成功",
						},
					},
				},
			},
			"/api/v1/tasks/{id}/pause": map[string]interface{}{
				"post": map[string]interface{}{
					"summary":     "暂停任务",
					"description": "暂停正在运行的任务",
					"tags":        []string{"任务管理"},
					"parameters": []map[string]interface{}{
						{
							"name":        "id",
							"in":          "path",
							"description": "任务 ID",
							"required":    true,
							"schema": map[string]interface{}{
								"type": "string",
							},
						},
					},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "暂停成功",
						},
					},
				},
			},
			"/api/v1/tasks/{id}/resume": map[string]interface{}{
				"post": map[string]interface{}{
					"summary":     "恢复任务",
					"description": "恢复已暂停的任务",
					"tags":        []string{"任务管理"},
					"parameters": []map[string]interface{}{
						{
							"name":        "id",
							"in":          "path",
							"description": "任务 ID",
							"required":    true,
							"schema": map[string]interface{}{
								"type": "string",
							},
						},
					},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "恢复成功",
						},
					},
				},
			},
			"/api/v1/tasks/{id}/logs": map[string]interface{}{
				"get": map[string]interface{}{
					"summary":     "查看任务日志",
					"description": "获取任务的执行日志",
					"tags":        []string{"任务管理"},
					"parameters": []map[string]interface{}{
						{
							"name":        "id",
							"in":          "path",
							"description": "任务 ID",
							"required":    true,
							"schema": map[string]interface{}{
								"type": "string",
							},
						},
					},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "成功返回日志列表",
						},
					},
				},
			},
			"/api/v1/dependencies": map[string]interface{}{
				"post": map[string]interface{}{
					"summary":     "添加任务依赖",
					"description": "添加 DAG 任务依赖关系",
					"tags":        []string{"任务依赖"},
					"requestBody": map[string]interface{}{
						"required": true,
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"required": []string{"parent_task_id", "child_task_id"},
									"properties": map[string]interface{}{
										"parent_task_id": map[string]interface{}{
											"type":        "string",
											"description": "父任务 ID",
										},
										"child_task_id": map[string]interface{}{
											"type":        "string",
											"description": "子任务 ID",
										},
									},
								},
							},
						},
					},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "添加成功",
						},
					},
				},
			},
			"/api/v1/statistics": map[string]interface{}{
				"get": map[string]interface{}{
					"summary":     "查看统计信息",
					"description": "获取任务执行统计信息（默认最近24小时）",
					"tags":        []string{"统计分析"},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "成功返回统计信息",
						},
					},
				},
			},
		},
		"components": map[string]interface{}{
			"schemas": map[string]interface{}{
				"Task": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id":             map[string]interface{}{"type": "integer"},
						"task_id":        map[string]interface{}{"type": "string"},
						"name":           map[string]interface{}{"type": "string"},
						"type":           map[string]interface{}{"type": "string"},
						"status":         map[string]interface{}{"type": "string"},
						"cron_expr":      map[string]interface{}{"type": "string"},
						"delay_seconds":  map[string]interface{}{"type": "integer"},
						"params":         map[string]interface{}{"type": "string"},
						"retry_count":    map[string]interface{}{"type": "integer"},
						"max_retry":      map[string]interface{}{"type": "integer"},
						"priority":       map[string]interface{}{"type": "integer"},
						"timeout":        map[string]interface{}{"type": "integer"},
						"executed_node":  map[string]interface{}{"type": "string"},
						"created_at":     map[string]interface{}{"type": "string", "format": "date-time"},
						"updated_at":     map[string]interface{}{"type": "string", "format": "date-time"},
						"next_run_time":  map[string]interface{}{"type": "string", "format": "date-time"},
					},
				},
				"Pagination": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"page":        map[string]interface{}{"type": "integer"},
						"page_size":   map[string]interface{}{"type": "integer"},
						"total":       map[string]interface{}{"type": "integer"},
						"total_pages": map[string]interface{}{"type": "integer"},
					},
				},
			},
		},
		"tags": []map[string]interface{}{
			{
				"name":        "系统",
				"description": "系统相关接口",
			},
			{
				"name":        "任务管理",
				"description": "任务的增删改查操作",
			},
			{
				"name":        "任务依赖",
				"description": "DAG 任务依赖管理",
			},
			{
				"name":        "统计分析",
				"description": "任务执行统计分析",
			},
		},
	}

	c.JSON(http.StatusOK, spec)
}
