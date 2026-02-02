package api

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// AutoExportAPI 自动导出 API 文档（无需注释）
func AutoExportAPI(router *gin.Engine, outputPath string) error {
	spec := generateOpenAPIFromRoutes(router)

	data, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(outputPath, data, 0644)
}

// generateOpenAPIFromRoutes 从路由自动生成 OpenAPI 文档
func generateOpenAPIFromRoutes(router *gin.Engine) map[string]interface{} {
	routes := router.Routes()

	spec := map[string]interface{}{
		"openapi": "3.0.0",
		"info": map[string]interface{}{
			"title":       "任务调度平台 API",
			"version":     "1.0.0",
			"description": "自动生成的 API 文档",
		},
		"servers": []map[string]string{
			{"url": "http://localhost:8080"},
		},
		"paths": make(map[string]interface{}),
		"tags": []map[string]string{
			{"name": "系统", "description": "系统接口"},
			{"name": "任务管理", "description": "任务管理接口"},
			{"name": "任务依赖", "description": "任务依赖接口"},
			{"name": "统计分析", "description": "统计分析接口"},
		},
	}

	paths := make(map[string]map[string]interface{})

	for _, route := range routes {
		// 跳过 swagger 路由
		if strings.Contains(route.Path, "swagger") {
			continue
		}

		path := route.Path
		method := strings.ToLower(route.Method)

		if paths[path] == nil {
			paths[path] = make(map[string]interface{})
		}

		paths[path][method] = buildOperationFromRoute(route)
	}

	spec["paths"] = paths
	return spec
}

// buildOperationFromRoute 根据路由构建操作定义
func buildOperationFromRoute(route gin.RouteInfo) map[string]interface{} {
	method := route.Method
	path := route.Path

	op := map[string]interface{}{
		"summary":     inferSummary(method, path),
		"description": inferDescription(method, path),
		"tags":        inferTags(path),
		"responses": map[string]interface{}{
			"200": map[string]interface{}{
				"description": "成功",
				"content": map[string]interface{}{
					"application/json": map[string]interface{}{
						"schema": map[string]string{"type": "object"},
					},
				},
			},
		},
	}

	// 添加路径参数
	params := extractPathParams(path)
	if len(params) > 0 {
		var parameters []map[string]interface{}
		for _, param := range params {
			parameters = append(parameters, map[string]interface{}{
				"name":     param,
				"in":       "path",
				"required": true,
				"schema":   map[string]string{"type": "string"},
			})
		}
		op["parameters"] = parameters
	}

	// POST/PUT/PATCH 添加请求体
	if method == "POST" || method == "PUT" || method == "PATCH" {
		op["requestBody"] = map[string]interface{}{
			"content": map[string]interface{}{
				"application/json": map[string]interface{}{
					"schema": map[string]string{"type": "object"},
				},
			},
		}
	}

	return op
}

// extractPathParams 提取路径参数 (:id -> id)
func extractPathParams(path string) []string {
	var params []string
	for _, seg := range strings.Split(path, "/") {
		if strings.HasPrefix(seg, ":") {
			params = append(params, strings.TrimPrefix(seg, ":"))
		}
	}
	return params
}

// inferTags 自动推断标签
func inferTags(path string) []string {
	if strings.Contains(path, "/tasks") {
		return []string{"任务管理"}
	}
	if strings.Contains(path, "/dependencies") {
		return []string{"任务依赖"}
	}
	if strings.Contains(path, "/statistics") {
		return []string{"统计分析"}
	}
	if strings.Contains(path, "/health") {
		return []string{"系统"}
	}
	return []string{"其他"}
}

// inferSummary 自动推断摘要
func inferSummary(method, path string) string {
	if strings.Contains(path, "/pause") {
		return "暂停任务"
	}
	if strings.Contains(path, "/resume") {
		return "恢复任务"
	}
	if strings.Contains(path, "/logs") {
		return "获取任务日志"
	}
	if strings.Contains(path, "/health") {
		return "健康检查"
	}
	if strings.Contains(path, "/statistics") {
		return "获取统计信息"
	}
	if strings.Contains(path, "/dependencies") {
		return "添加任务依赖"
	}

	// 根据方法推断
	hasParam := strings.Contains(path, ":")
	switch method {
	case "GET":
		if hasParam {
			return "获取单个任务"
		}
		return "获取任务列表"
	case "POST":
		return "创建任务"
	case "PUT", "PATCH":
		return "更新任务"
	case "DELETE":
		return "删除任务"
	}
	return path
}

// inferDescription 自动推断描述
func inferDescription(method, path string) string {
	summary := inferSummary(method, path)
	return summary + "（自动生成）"
}

// ExportAPIDocs 导出 API 文档端点
func (h *Handler) ExportAPIDocs(c *gin.Context) {
	router := c.MustGet("router").(*gin.Engine)
	spec := generateOpenAPIFromRoutes(router)
	c.JSON(200, spec)
}
