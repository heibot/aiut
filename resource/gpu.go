package resource

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/stretchr/testify/mock"
)

// GPUInfo 表示GPU的信息
type GPUInfo struct {
	ID            string
	Name          string
	MemoryTotal   int64  // 总内存（字节）
	MemoryUsed    int64  // 已使用内存（字节）
	Utilization   int    // 利用率百分比 0-100
	Temperature   int    // 温度（摄氏度）
	Power         int    // 功耗（瓦特）
	Status        string // 状态："available", "allocated", "offline", "error"
	NodeName      string
	DriverVersion string
}

// GPUAllocation 表示GPU分配
type GPUAllocation struct {
	GPUID     string
	JobID     string
	PodName   string
	StartTime time.Time
	EndTime   *time.Time
}

// GPUManager 定义GPU资源管理接口
type GPUManager interface {
	// GetAvailableGPUs 返回节点上可用GPU的数量
	GetAvailableGPUs(nodeName string) (int, error)

	// GetGPUInfo 返回特定GPU的详细信息
	GetGPUInfo(gpuID string) (*GPUInfo, error)

	// ListGPUs 返回节点上的所有GPU
	ListGPUs(nodeName string) ([]*GPUInfo, error)

	// AllocateGPU 为任务分配GPU
	AllocateGPU(nodeName string, jobID string, podName string) (string, error)

	// ReleaseGPU 释放GPU分配
	ReleaseGPU(gpuID string) error

	// GetGPUAllocations 返回当前GPU分配
	GetGPUAllocations() ([]*GPUAllocation, error)

	// UpdateGPUStatus 更新GPU状态
	UpdateGPUStatus(gpuID string, status string) error

	// WatchGPUChanges 监听GPU状态变化
	WatchGPUChanges(ctx context.Context) (<-chan *GPUInfo, error)
}

// MockGPUManager 是GPUManager的Mock实现
type MockGPUManager struct {
	mock.Mock
	gpus        map[string]*GPUInfo
	allocations map[string]*GPUAllocation
	watchers    []chan *GPUInfo
	mu          sync.RWMutex
}

// NewMockGPUManager 创建新的Mock GPU管理器
func NewMockGPUManager() *MockGPUManager {
	return &MockGPUManager{
		gpus:        make(map[string]*GPUInfo),
		allocations: make(map[string]*GPUAllocation),
	}
}

// GetAvailableGPUs Mock获取可用GPU数量
func (m *MockGPUManager) GetAvailableGPUs(nodeName string) (int, error) {
	args := m.Called(nodeName)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()
		count := 0
		for _, gpu := range m.gpus {
			if gpu.NodeName == nodeName && gpu.Status == "available" {
				count++
			}
		}
		return count, nil
	}

	return args.Int(0), args.Error(1)
}

// GetGPUInfo Mock获取GPU信息
func (m *MockGPUManager) GetGPUInfo(gpuID string) (*GPUInfo, error) {
	args := m.Called(gpuID)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()
		if gpu, exists := m.gpus[gpuID]; exists {
			return gpu, nil
		}
		return nil, fmt.Errorf("GPU %s not found", gpuID)
	}

	return nil, args.Error(1)
}

// ListGPUs Mock列出节点上的GPU
func (m *MockGPUManager) ListGPUs(nodeName string) ([]*GPUInfo, error) {
	args := m.Called(nodeName)

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()
		var gpus []*GPUInfo
		for _, gpu := range m.gpus {
			if gpu.NodeName == nodeName {
				gpus = append(gpus, gpu)
			}
		}
		return gpus, nil
	}

	return nil, args.Error(1)
}

// AllocateGPU Mock GPU分配
func (m *MockGPUManager) AllocateGPU(nodeName string, jobID string, podName string) (string, error) {
	args := m.Called(nodeName, jobID, podName)

	if args.Error(1) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()

		// 查找可用GPU
		for gpuID, gpu := range m.gpus {
			if gpu.NodeName == nodeName && gpu.Status == "available" {
				// 分配GPU
				gpu.Status = "allocated"
				allocation := &GPUAllocation{
					GPUID:     gpuID,
					JobID:     jobID,
					PodName:   podName,
					StartTime: time.Now(),
				}
				m.allocations[gpuID] = allocation
				m.notifyWatchers(gpu)
				return gpuID, nil
			}
		}
		return "", fmt.Errorf("no available GPUs on node %s", nodeName)
	}

	return args.String(0), args.Error(1)
}

// ReleaseGPU Mock GPU释放
func (m *MockGPUManager) ReleaseGPU(gpuID string) error {
	args := m.Called(gpuID)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()

		if gpu, exists := m.gpus[gpuID]; exists {
			gpu.Status = "available"
			delete(m.allocations, gpuID)
			m.notifyWatchers(gpu)
		}
	}

	return args.Error(0)
}

// GetGPUAllocations Mock获取当前分配
func (m *MockGPUManager) GetGPUAllocations() ([]*GPUAllocation, error) {
	args := m.Called()

	if args.Error(1) == nil {
		m.mu.RLock()
		defer m.mu.RUnlock()
		allocations := make([]*GPUAllocation, 0, len(m.allocations))
		for _, allocation := range m.allocations {
			allocations = append(allocations, allocation)
		}
		return allocations, nil
	}

	return nil, args.Error(1)
}

// UpdateGPUStatus Mock更新GPU状态
func (m *MockGPUManager) UpdateGPUStatus(gpuID string, status string) error {
	args := m.Called(gpuID, status)

	if args.Error(0) == nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		if gpu, exists := m.gpus[gpuID]; exists {
			gpu.Status = status
			m.notifyWatchers(gpu)
		}
	}

	return args.Error(0)
}

// WatchGPUChanges Mock监听GPU变化
func (m *MockGPUManager) WatchGPUChanges(ctx context.Context) (<-chan *GPUInfo, error) {
	args := m.Called(ctx)

	if args.Error(1) == nil {
		ch := make(chan *GPUInfo, 100)
		m.mu.Lock()
		defer m.mu.Unlock()
		m.watchers = append(m.watchers, ch)

		// 发送初始GPU
		go func() {
			for _, gpu := range m.gpus {
				select {
				case ch <- gpu:
				case <-ctx.Done():
					return
				}
			}
		}()

		return ch, nil
	}

	return nil, args.Error(1)
}

// notifyWatchers 通知所有监听器GPU变化
func (m *MockGPUManager) notifyWatchers(gpu *GPUInfo) {
	for _, ch := range m.watchers {
		select {
		case ch <- gpu:
		default:
			// 通道已满，跳过
		}
	}
}

// AddGPU 向Mock管理器添加GPU用于测试
func (m *MockGPUManager) AddGPU(gpu *GPUInfo) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gpus[gpu.ID] = gpu
}

// RemoveGPU 从Mock管理器移除GPU
func (m *MockGPUManager) RemoveGPU(gpuID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.gpus, gpuID)
}

// SetGPUStatus 设置GPU状态用于测试
func (m *MockGPUManager) SetGPUStatus(gpuID string, status string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if gpu, exists := m.gpus[gpuID]; exists {
		gpu.Status = status
	}
}
