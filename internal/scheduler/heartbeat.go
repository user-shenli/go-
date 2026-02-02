package scheduler

import (
	"context"
	"fmt"
	"net"
	"time"

	"task-scheduler/internal/config"
	"task-scheduler/internal/model"
	"task-scheduler/internal/repository"
)

// HeartbeatManager 心跳管理器
type HeartbeatManager struct {
	cfg    *config.SchedulerConfig
	repo   *repository.TaskRepository
	nodeID string
	ip     string
	ctx    context.Context
	cancel context.CancelFunc
}

// NewHeartbeatManager 创建心跳管理器
func NewHeartbeatManager(cfg *config.SchedulerConfig, repo *repository.TaskRepository, nodeID string) *HeartbeatManager {
	ctx, cancel := context.WithCancel(context.Background())

	ip := getLocalIP()

	return &HeartbeatManager{
		cfg:    cfg,
		repo:   repo,
		nodeID: nodeID,
		ip:     ip,
		ctx:    ctx,
		cancel: cancel,
	}
}

// Start 启动心跳
func (h *HeartbeatManager) Start() {
	ticker := time.NewTicker(time.Duration(h.cfg.HeartbeatInterval) * time.Second)
	defer ticker.Stop()

	// 立即发送一次心跳
	h.sendHeartbeat()

	for {
		select {
		case <-ticker.C:
			h.sendHeartbeat()
		case <-h.ctx.Done():
			fmt.Println("Heartbeat manager stopped")
			return
		}
	}
}

// sendHeartbeat 发送心跳
func (h *HeartbeatManager) sendHeartbeat() {
	hb := &model.NodeHeartbeat{
		NodeID:        h.nodeID,
		IP:            h.ip,
		Status:        "active",
		LastHeartbeat: time.Now(),
	}

	if err := h.repo.UpsertHeartbeat(context.Background(), hb); err != nil {
		fmt.Printf("Failed to send heartbeat: %v\n", err)
	} else {
		fmt.Printf("Heartbeat sent: node=%s, ip=%s\n", h.nodeID, h.ip)
	}
}

// Stop 停止心跳
func (h *HeartbeatManager) Stop() {
	h.cancel()
}

// CheckDeadNodes 检查死亡节点
func (h *HeartbeatManager) CheckDeadNodes() ([]*model.NodeHeartbeat, error) {
	timeout := time.Duration(h.cfg.HeartbeatTimeout) * time.Second
	allNodes, err := h.repo.GetActiveNodes(context.Background(), timeout)
	if err != nil {
		return nil, err
	}

	var deadNodes []*model.NodeHeartbeat
	now := time.Now()

	for _, node := range allNodes {
		if now.Sub(node.LastHeartbeat) > timeout {
			deadNodes = append(deadNodes, node)
			fmt.Printf("Dead node detected: %s (last heartbeat: %v)\n", node.NodeID, node.LastHeartbeat)
		}
	}

	return deadNodes, nil
}

// getLocalIP 获取本地IP
func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "unknown"
	}

	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				return ipNet.IP.String()
			}
		}
	}

	return "127.0.0.1"
}
